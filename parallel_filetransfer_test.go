package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Parallel-stream transfers share one writer across N streams keyed by the
// same transfer ID. The writer must close when the last chunk lands —
// before the fix it stayed open until daemon exit, and since os.Create opens
// O_RDWR, executing a freshly copied binary failed with ETXTBSY. (Found by
// cell's multi-host matrix, 2026-11-30.)
func TestParallelTransferClosesWriterOnLastChunk(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "bin")
	td := &TargetDaemon{}

	init := &Message{
		Type:            "file_transfer",
		ID:              "xfer1",
		Mode:            "scp",
		SrcPath:         "src",
		DstPath:         dst,
		Chunked:         true,
		TotalChunks:     4,
		TotalSize:       40,
		ChunkSizeBytes:  10,
		ParallelStreams: 2,
	}
	// Both streams send the same init with the same transfer ID.
	td.beginChunkedTransfer(init)
	td.beginChunkedTransfer(init)

	td.reMu.Lock()
	r := td.reassembly["xfer1"]
	td.reMu.Unlock()
	if r == nil {
		t.Fatal("no reassembly entry")
	}
	if r.fileWriter == nil {
		t.Fatal("writer not opened")
	}

	// Three of four chunks: writer must stay open.
	for seq := 0; seq < 3; seq++ {
		r2 := td.reassembly["xfer1"]
		if r2 == nil {
			t.Fatalf("entry dropped after %d chunks", seq)
		}
		r2.seq = seq
		td.writeChunkData(r2, []byte("0123456789"))
	}
	if td.reassembly["xfer1"].fileWriter == nil {
		t.Fatal("writer closed before last chunk")
	}

	// Final chunk: writer must close.
	r3 := td.reassembly["xfer1"]
	r3.seq = 3
	td.writeChunkData(r3, []byte("0123456789"))
	if td.reassembly["xfer1"].fileWriter != nil {
		t.Fatal("writer still open after last chunk — fd leak")
	}

	// Content must be correct at the seek offsets.
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if len(data) != 40 {
		t.Fatalf("size = %d, want 40", len(data))
	}
}

// The first stream's final chunk must not drop the reassembly entry while
// other streams still have chunks in flight — otherwise their trailing
// chunks error out as unknown transfers.
func TestParallelFirstFinalKeepsEntry(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "bin")
	td := &TargetDaemon{}
	init := &Message{
		Type:            "file_transfer",
		ID:              "xfer2",
		Mode:            "scp",
		DstPath:         dst,
		Chunked:         true,
		TotalChunks:     4,
		ChunkSizeBytes:  10,
		ParallelStreams: 2,
	}
	td.beginChunkedTransfer(init)
	r := td.reassembly["xfer2"]
	r.id = "xfer2"

	td.finishReassembly(r) // stream 1 of 2 finishes
	if td.reassembly["xfer2"] == nil {
		t.Fatal("entry dropped after first stream final — trailing chunks of other streams would error")
	}
	td.finishReassembly(r) // stream 2 of 2 finishes
	if td.reassembly["xfer2"] != nil {
		t.Fatal("entry kept after all streams finished")
	}
}

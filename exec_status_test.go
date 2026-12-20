package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

// Reply with fixed results; no command is executed. Older relays omit zero.
func TestExecProcessStatus(t *testing.T) {
	t.Setenv("RCMD_CONFIG_DIR", t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrader websocket.Upgrader
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Close()
		var req Message
		if err := c.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		result := okResult(req.ID, "fixture", "", 3, 1)
		switch {
		case req.Type == "execute_multi":
			if req.Targets[1] == "good" {
				result = okResult(req.ID, "fixture", "", 0, 1)
			}
			result = &Message{Type: "multi_result", ID: req.ID, Results: map[string]*Message{
				"a": okResult("a", "", "", 0, 1), req.Targets[1]: result,
			}}
		case req.Target == "unavailable":
			result = errResult(req.ID, "target not connected")
		case req.Stream:
			result = streamEndOK(req.ID, 3, 1)
		case req.Target == "a":
			result = okResult(req.ID, "fixture", "", 0, 1)
		}
		if err := c.WriteJSON(result); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	if err := setRelay(server.URL, "test"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b", "good", "unavailable"} {
		if err := addTarget(name, "fixture"); err != nil {
			t.Fatal(err)
		}
	}
	captureStdout(t, func() {
		assertExitCode(t, 3, func() {
			handleExecFlags([]string{"--target", "b", "--cmd", "fixture", "--propagate-exit"})
		})
	})
	for _, tc := range []struct {
		name, args string
		want       int
		contains   string
	}{
		{"zero", "--target a", 0, `"exit_code": 0`},
		{"zero opt in", "--target a --propagate-exit", 0, `"exit_code": 0`},
		{"unavailable", "--target unavailable --propagate-exit", 1, "target not connected"},
		{"multi success", "--targets a,good --format json --propagate-exit", 0, `"exit_code": 0`},
		{"default", "--target b", 0, `"exit_code": 3`},
		{"single", "--target b --propagate-exit", 3, `"exit_code": 3`},
		{"stream", "--target b --stream --propagate-exit", 3, `"exit_code":3`},
		{"multi default", "--targets a,b --format json", 0, `"exit_code": 0`},
		{"multi json", "--targets a,b --format json --propagate-exit", 1, `"exit_code": 3`},
		{"multi table", "--targets a,b --propagate-exit", 1, "EXIT 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				run := func() { handleExecSubcommand(append(strings.Fields(tc.args), "--cmd", "fixture")) }
				if tc.want == 0 {
					assertExitCodeSuccess(t, run)
				} else {
					assertExitCode(t, tc.want, run)
				}
			})
			if !strings.Contains(out, tc.contains) {
				t.Errorf("want %s in %s", tc.contains, out)
			}
			if strings.Contains(tc.args, "--format json") {
				var obj map[string]json.RawMessage
				if err := json.Unmarshal([]byte(out), &obj); err != nil || obj["exit_code"] != nil {
					t.Errorf("unexpected envelope: %s", out)
				}
			}
		})
	}
}

func TestCommandStatusUnavailable(t *testing.T) {
	for _, result := range []*Message{nil, errResult("id", "not connected"), okResult("id", "", "", -1, 0), okResult("id", "", "", 256, 0)} {
		if got := commandExit(result); got != ExitExecError {
			t.Errorf("status %d for %+v", got, result)
		}
	}
	data, err := json.Marshal(commandJSON(errResult("id", "not connected")))
	if err != nil || strings.Contains(string(data), "exit_code") {
		t.Errorf("unexpected process status: %s, %v", data, err)
	}
}

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	ID      any             `json:"id"`
}

var (
	mu       sync.Mutex
	nextHost = int64(1)
	pending  = map[int64]chan hostReply{}
	outMu    sync.Mutex
)

type hostReply struct {
	result json.RawMessage
	err    string
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 8<<20)
	for in.Scan() {
		line := in.Bytes()
		if len(line) == 0 {
			continue
		}
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(line, &probe); err != nil {
			continue
		}
		if _, hasMethod := probe["method"]; !hasMethod {
			var resp struct {
				ID     any             `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(line, &resp); err != nil {
				continue
			}
			idNum, ok := asInt64(resp.ID)
			if !ok {
				continue
			}
			mu.Lock()
			ch := pending[idNum]
			delete(pending, idNum)
			mu.Unlock()
			if ch == nil {
				continue
			}
			msg := ""
			if resp.Error != nil {
				msg = resp.Error.Message
			}
			ch <- hostReply{result: resp.Result, err: msg}
			continue
		}

		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		go handleRequest(req)
	}
}

func handleRequest(req request) {
	switch req.Method {
	case "fleet.handshake", "fleet.ping", "ext.activate", "ext.deactivate", "ext.health", "ext.upgrade":
		reply(req.ID, map[string]any{"ok": true})
	case "fleet.shutdown":
		reply(req.ID, map[string]any{"ok": true})
		os.Exit(0)
	case "ext.filemanager.roots":
		raw, err := hostCall("fleet.files.roots", map[string]any{})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.list":
		var p struct {
			Path string `json:"path"`
		}
		_ = json.Unmarshal(req.Params, &p)
		raw, err := hostCall("fleet.files.list", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.mkdir":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.mkdir", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.rename", "ext.filemanager.move":
		var p struct {
			From string `json:"from"`
			To   string `json:"to"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			replyErr(req.ID, "from/to required")
			return
		}
		method := "fleet.files.rename"
		if req.Method == "ext.filemanager.move" {
			method = "fleet.files.move"
		}
		raw, err := hostCall(method, map[string]any{"from": strings.TrimSpace(p.From), "to": strings.TrimSpace(p.To)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.copy":
		var p struct {
			From string `json:"from"`
			To   string `json:"to"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			replyErr(req.ID, "from/to required")
			return
		}
		raw, err := hostCall("fleet.files.copy", map[string]any{"from": strings.TrimSpace(p.From), "to": strings.TrimSpace(p.To)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.remove":
		var p struct {
			Path      string `json:"path"`
			Recursive bool   `json:"recursive"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.remove", map[string]any{"path": strings.TrimSpace(p.Path), "recursive": p.Recursive})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.bulk":
		var p struct {
			Op      string   `json:"op"`
			Paths   []string `json:"paths"`
			To      string   `json:"to"`
			Confirm bool     `json:"confirm"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			replyErr(req.ID, "invalid bulk params")
			return
		}
		res, err := runBulk(p.Op, p.Paths, p.To, p.Confirm)
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, res)
	case "ext.filemanager.readText":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.readText", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.checksum":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.checksum", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.preview":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.readBase64", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	case "ext.filemanager.mediainfo":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || strings.TrimSpace(p.Path) == "" {
			replyErr(req.ID, "path required")
			return
		}
		raw, err := hostCall("fleet.files.mediainfo", map[string]any{"path": strings.TrimSpace(p.Path)})
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, json.RawMessage(raw))
	default:
		replyErr(req.ID, fmt.Sprintf("method not found: %s", req.Method))
	}
}

func runBulk(op string, paths []string, to string, confirm bool) (map[string]any, error) {
	op = strings.ToLower(strings.TrimSpace(op))
	switch op {
	case "move", "copy", "remove":
	default:
		return nil, fmt.Errorf("op must be move|copy|remove")
	}
	clean := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p != "" {
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		return nil, fmt.Errorf("paths required")
	}
	if len(clean) > 200 {
		return nil, fmt.Errorf("too many paths (max 200)")
	}
	if op == "remove" && !confirm {
		return nil, fmt.Errorf("confirm:true required for remove")
	}
	dest := strings.TrimSpace(to)
	if (op == "move" || op == "copy") && dest == "" {
		return nil, fmt.Errorf("to destination directory required")
	}
	done := 0
	failed := 0
	errors := make([]string, 0)
	for _, from := range clean {
		var err error
		switch op {
		case "remove":
			_, err = hostCall("fleet.files.remove", map[string]any{"path": from, "recursive": true})
		case "move":
			_, err = hostCall("fleet.files.move", map[string]any{"from": from, "to": joinDest(dest, filepath.Base(from))})
		case "copy":
			_, err = hostCall("fleet.files.copy", map[string]any{"from": from, "to": joinDest(dest, filepath.Base(from))})
		}
		if err != nil {
			failed++
			errors = append(errors, from+": "+err.Error())
			continue
		}
		done++
	}
	return map[string]any{
		"ok":     failed == 0,
		"op":     op,
		"done":   done,
		"failed": failed,
		"total":  len(clean),
		"errors": errors,
	}, nil
}

func joinDest(dir, name string) string {
	dir = strings.TrimRight(dir, "/")
	return dir + "/" + name
}

func hostCall(method string, params any) (json.RawMessage, error) {
	ch := make(chan hostReply, 1)
	mu.Lock()
	id := nextHost
	nextHost++
	pending[id] = ch
	mu.Unlock()

	b, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
		"id":      id,
	})
	if err != nil {
		mu.Lock()
		delete(pending, id)
		mu.Unlock()
		return nil, err
	}
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()

	select {
	case reply := <-ch:
		if reply.err != "" {
			return nil, fmt.Errorf("%s", reply.err)
		}
		if len(reply.result) == 0 {
			return json.RawMessage("null"), nil
		}
		return reply.result, nil
	case <-time.After(60 * time.Second):
		mu.Lock()
		delete(pending, id)
		mu.Unlock()
		return nil, fmt.Errorf("host call timeout")
	}
}

func reply(id any, result any) {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "result": result, "id": id})
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()
}

func replyErr(id any, msg string) {
	b, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"error":   map[string]any{"code": -32000, "message": msg},
		"id":      id,
	})
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()
}

func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}

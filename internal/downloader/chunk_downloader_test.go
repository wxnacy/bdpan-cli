package downloader

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// TestDownloadChunkRetriesAfterReset 验证分片连接中途被重置后会自动重试并从断点续传。
func TestDownloadChunkRetriesAfterReset(t *testing.T) {
	oldInterval := chunkRetryInterval
	chunkRetryInterval = 0
	defer func() { chunkRetryInterval = oldInterval }()

	data := bytes.Repeat([]byte("0123456789abcdef"), 8*1024) // 128KB

	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rng := strings.TrimPrefix(r.Header.Get("Range"), "bytes=")
		parts := strings.SplitN(rng, "-", 2)
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		if atomic.AddInt32(&calls, 1) == 1 {
			// 第一次：发一半数据后直接断开连接，模拟 connection reset
			conn, buf, err := w.(http.Hijacker).Hijack()
			if err != nil {
				return
			}
			part := (end - start + 1) / 2
			fmt.Fprintf(buf, "HTTP/1.1 206 Partial Content\r\nContent-Length: %d\r\n\r\n", end-start+1)
			buf.Write(data[start : start+part])
			buf.Flush()
			if tc, ok := conn.(*net.TCPConn); ok {
				tc.SetLinger(0)
			}
			conn.Close()
			return
		}

		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(data)))
		w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
		w.WriteHeader(http.StatusPartialContent)
		w.Write(data[start : end+1])
	}))
	defer srv.Close()

	tmp := t.TempDir()
	cacheDir := filepath.Join(tmp, "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		t.Fatal(err)
	}
	d := NewChunkDownloader(srv.URL, filepath.Join(tmp, "out.bin"), cacheDir)
	d.TotalSize = int64(len(data))
	d.calculateChunks()

	if len(d.Chunks) != 1 {
		t.Fatalf("want 1 chunk, got %d", len(d.Chunks))
	}
	if err := d.downloadChunk(d.Chunks[0]); err != nil {
		t.Fatalf("downloadChunk: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("want 2 requests, got %d", got)
	}

	got, err := os.ReadFile(d.getChunkPath(0))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("chunk data mismatch: got %d bytes, want %d", len(got), len(data))
	}
}

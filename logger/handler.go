package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"sync"
)

type SlogFlatHandler struct {
	out    io.Writer
	mu     sync.Mutex
	opts   slog.HandlerOptions
	groups []string
	attrs  []slog.Attr
}

func NewSlogFlatHandler(w io.Writer, opts *slog.HandlerOptions) *SlogFlatHandler {
	h := &SlogFlatHandler{out: w}
	if opts != nil {
		h.opts = *opts
	}
	return h
}

func (h *SlogFlatHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func (h *SlogFlatHandler) Handle(ctx context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	// 获取调用者的文件名和行号
	_, file, line, ok := runtime.Caller(4) // 调整这个数字可能需要根据你的调用栈深度
	if !ok {
		file = "???"
		line = 0
	}

	file = filepath.Base(file)

	// 格式化时间
	timeStr := r.Time.Format("2006/01/02 15:04:05")

	// 构建日志消息
	msg := fmt.Sprintf("[%s] [%s] [%s:%d] %s",
		timeStr,
		r.Level.String(),
		file,
		line,
		r.Message)

	// 添加属性
	if len(h.attrs) > 0 || r.NumAttrs() > 0 {
		msg += " "
		for _, attr := range h.attrs {
			msg += fmt.Sprintf("%s=%v ", attr.Key, attr.Value)
		}
		r.Attrs(func(attr slog.Attr) bool {
			msg += fmt.Sprintf("%s=%v ", attr.Key, attr.Value)
			return true
		})
	}

	msg += "\n"

	// 写入日志
	_, err := h.out.Write([]byte(msg))
	return err
}

func (h *SlogFlatHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandler := *h
	newHandler.attrs = append(newHandler.attrs, attrs...)
	return &newHandler
}

func (h *SlogFlatHandler) WithGroup(name string) slog.Handler {
	newHandler := *h
	newHandler.groups = append(newHandler.groups, name)
	return &newHandler
}

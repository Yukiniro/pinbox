package library

import "errors"

// User-facing errors are Chinese so the workbench can show them as-is.
var (
	ErrNotFound      = errors.New("找不到资料库文件夹")
	ErrNotDir        = errors.New("所选路径不是文件夹")
	ErrNotLibrary    = errors.New("该文件夹不是 Pinbox 资料库")
	ErrCorrupt       = errors.New("资料库数据库已损坏，无法打开")
	ErrNotEmpty      = errors.New("该文件夹不是空文件夹，无法在此新建资料库")
	ErrAlreadyExists = errors.New("该文件夹已经是资料库，请使用「打开资料库」")
	ErrClosed        = errors.New("资料库已关闭")
	ErrAbsPath       = errors.New("资料库只能保存相对路径")
	ErrPathEscape    = errors.New("资料库路径不能指向文件夹之外")
	ErrUnsupported   = errors.New("这些数据由更新版本的 Pinbox 创建，请升级 Pinbox 后再打开")
)

// Error wraps a sentinel with the path that caused it.
type Error struct {
	Err  error
	Path string
	Hint string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	msg := e.Err.Error()
	if e.Path != "" {
		msg += "：" + e.Path
	}
	if e.Hint != "" {
		msg += "。" + e.Hint
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

func wrap(err error, path, hint string) error {
	if err == nil {
		return nil
	}
	return &Error{Err: err, Path: path, Hint: hint}
}

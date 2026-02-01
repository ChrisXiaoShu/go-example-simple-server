package syserr

import (
	"fmt"
	"io"

	"github.com/pkg/errors"
)

var (
	ErrInternalServerError      = NewSysError("00001", "internal_server_error")
	ErrUnauthorized             = NewSysError("10001", "unauthorized")
	ErrForbidden                = NewSysError("10002", "forbidden")
	ErrValidationFailure        = NewSysError("10003", "validation_failure")
	ErrEntityNotFound           = NewSysError("20001", "entity_not_found")
	ErrEntityExisted            = NewSysError("20002", "entity_existed")
	ErrEntityCreationFailure    = NewSysError("20003", "entity_creation_failure")
	ErrInvalidSyncTaskType      = NewSysError("30001", "invalid_sync_task_type")
	ErrInvalidSyncTaskStatus    = NewSysError("30002", "invalid_sync_task_status")
	ErrInvalidNewSyncTaskStatus = NewSysError("30003", "invalid_new_sync_task_status")
	ErrInvalidSyncTaskDetail    = NewSysError("30004", "invalid_sync_task_detail")
	ErrPerformTaskFailure       = NewSysError("31001", "perform_task_failure")
	ErrEventPublishFailure      = NewSysError("90001", "event_publish_failure")
)

var _ error = (*SysErr)(nil)

type SysErr struct {
	code     string
	message  string
	internal error
}

func NewSysError(code string, message string) *SysErr {
	return &SysErr{
		code:    code,
		message: message,
	}
}

func NewWithMessage(message string) *SysErr {
	return &SysErr{message: message}
}

func (e *SysErr) WithSelfInternal() *SysErr {
	return e.WithInternal(errors.New(e.message))
}

func (e *SysErr) WithInternal(err error) *SysErr {
	e.internal = errors.WithStack(err)
	return e
}

func (e *SysErr) Internal() error {
	return e.internal
}

func (e *SysErr) Code() string {
	return e.code
}

func (e *SysErr) Error() string {
	if e.internal == nil {
		return e.message
	}

	return fmt.Sprintf("%s:%s", e.message, e.internal.Error())
}

func (e *SysErr) Format(s fmt.State, verb rune) {
	if e.internal == nil {
		_, _ = io.WriteString(s, e.message)
		return
	}

	switch verb {
	case 'v':
		if s.Flag('+') {
			_, _ = io.WriteString(s, fmt.Sprintf("%s\n%+v", e.message, e.internal))
			return
		}
		fallthrough
	case 's', 'q':
		_, _ = io.WriteString(s, fmt.Sprintf("%s : %v", e.message, e.internal.Error()))
	}
}

func (e *SysErr) Unwrap() error {
	return errors.Unwrap(e.internal)
}

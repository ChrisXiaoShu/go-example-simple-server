package persistence

import (
	"fmt"
	"io"

	"github.com/pkg/errors"
)

var (
	ErrMultiErrors                = NewPersistenceErrWithMessage("multi_errors")
	ErrBeginTxFailure             = NewPersistenceErrWithMessage("begin_tx_failure")
	ErrRollbackTxFailure          = NewPersistenceErrWithMessage("rollback_tx_failure")
	ErrCommitTxFailure            = NewPersistenceErrWithMessage("commit_tx_failure")
	ErrInvalidArguments           = NewPersistenceErrWithMessage("invalid arguments")
	ErrRecordNotFound             = NewPersistenceErrWithMessage("record not found")
	ErrUnexpectedMultiRecordFound = NewPersistenceErrWithMessage("unexpected multi record found")
	ErrDuplicateKey               = NewPersistenceErrWithMessage("duplicate key")
	ErrRecordReferenced           = NewPersistenceErrWithMessage("record referenced")
	ErrRecordDeleted              = NewPersistenceErrWithMessage("record already deleted")
	ErrEntityOperation            = NewPersistenceErrWithMessage("entity operation failed")
)

var _ error = (*PersistenceErr)(nil)

type PersistenceErr struct {
	message  string
	internal error
}

func NewPersistenceErr() *PersistenceErr {
	// indicates that this is an unhandled internal error
	return NewPersistenceErrWithMessage("uncategorized")
}

func NewPersistenceErrWithMessage(message string) *PersistenceErr {
	return &PersistenceErr{message: message}
}

func (e *PersistenceErr) WithSelfInternal() *PersistenceErr {
	return e.WithInternal(errors.New(e.message))
}

func (e *PersistenceErr) WithInternal(err error) *PersistenceErr {
	e.internal = errors.WithStack(err)
	return e
}

func (e *PersistenceErr) Internal() error {
	return e.internal
}

func (e *PersistenceErr) Error() string {
	return e.message
}

func (e *PersistenceErr) Format(s fmt.State, verb rune) {
	if e.internal == nil {
		_, _ = io.WriteString(s, e.message)
		return
	}

	switch verb {
	case 'v':
		if s.Flag('+') {
			_, _ = io.WriteString(s, fmt.Sprintf("%v\n%+v", e.message, e.internal))
			return
		}
		fallthrough
	case 's', 'q':
		_, _ = io.WriteString(s, fmt.Sprintf("%v : %v", e.message, e.internal.Error()))
	}
}

func (e *PersistenceErr) Unwrap() error {
	return errors.Unwrap(e.internal)
}

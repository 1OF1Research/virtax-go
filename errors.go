package virtax

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/known/anypb"

	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
)

// Class is the family a refusal belongs to — the same six families the
// cluster's own tools sort refusals into, with Other for anything else.
type Class int

const (
	ClassOther Class = iota
	// ClassInvalid: the request itself is not one the API takes.
	ClassInvalid
	// ClassForbidden: the key does not allow this.
	ClassForbidden
	// ClassMissing: what was named is not there.
	ClassMissing
	// ClassConflict: the cluster's state right now refuses it; asking again
	// later can be right.
	ClassConflict
	// ClassExhausted: a limit — the pool, a range, a quota — is used up.
	ClassExhausted
	// ClassUnavailable: a node or the cluster cannot answer now.
	ClassUnavailable
)

func (c Class) String() string {
	switch c {
	case ClassInvalid:
		return "invalid"
	case ClassForbidden:
		return "forbidden"
	case ClassMissing:
		return "missing"
	case ClassConflict:
		return "conflict"
	case ClassExhausted:
		return "exhausted"
	case ClassUnavailable:
		return "unavailable"
	default:
		return "other"
	}
}

// ExitCode is the exit code the cluster's own CLI gives a refusal of this
// class: 2 to 7 for the six classes, 1 for anything else.
func (c Class) ExitCode() int {
	switch c {
	case ClassInvalid:
		return 2
	case ClassForbidden:
		return 3
	case ClassMissing:
		return 4
	case ClassConflict:
		return 5
	case ClassExhausted:
		return 6
	case ClassUnavailable:
		return 7
	default:
		return 1
	}
}

// Error is a refusal from the cluster, decoded. The cluster answers a
// refusal as a google.rpc.Status whose details carry one typed failure
// message from the API's own protocol files (a NoSuchMachine, a
// WrongPhase, and so on); FromError unpacks it into Failure.
type Error struct {
	Class   Class
	Code    codes.Code
	Message string
	// Failure is the decoded failure message, or nil when the refusal
	// carried none (or one this build does not know).
	Failure proto.Message
	// FailureType is the failure's full protocol name, for example
	// "virtax.machine.NoSuchMachine".
	FailureType string

	cause error
}

func (e *Error) Error() string {
	if e.FailureType != "" {
		return fmt.Sprintf("virtax: %s (%s): %s", e.Class, e.FailureType, e.Message)
	}
	return fmt.Sprintf("virtax: %s: %s", e.Class, e.Message)
}

func (e *Error) Unwrap() error { return e.cause }

// IsClass reports whether err is a cluster refusal of the given class.
func IsClass(err error, class Class) bool {
	e, ok := FromError(err)
	return ok && e.Class == class
}

// FromError decodes err into an *Error when it is a gRPC refusal. The
// second result is false for any other error.
func FromError(err error) (*Error, bool) {
	if err == nil {
		return nil, false
	}
	if e, ok := err.(*Error); ok {
		return e, true
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil, false
	}
	out := &Error{Code: st.Code(), Message: st.Message(), cause: err}
	switch st.Code() {
	case codes.InvalidArgument:
		out.Class = ClassInvalid
	case codes.PermissionDenied, codes.Unauthenticated:
		out.Class = ClassForbidden
	case codes.NotFound:
		out.Class = ClassMissing
	case codes.AlreadyExists, codes.Aborted, codes.FailedPrecondition:
		out.Class = ClassConflict
	case codes.ResourceExhausted:
		out.Class = ClassExhausted
	case codes.Unavailable:
		out.Class = ClassUnavailable
	default:
		out.Class = ClassOther
	}
	for _, detail := range st.Proto().GetDetails() {
		msg, uerr := anypb.UnmarshalNew(detail, proto.UnmarshalOptions{Resolver: protoregistry.GlobalTypes})
		if uerr != nil {
			continue
		}
		out.Failure = msg
		out.FailureType = string(msg.ProtoReflect().Descriptor().FullName())
		break
	}
	return out, true
}

// fail turns an error from a generated client into the decoded form when
// it is a cluster refusal, and leaves any other error as it is.
func fail(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := FromError(err); ok {
		return e
	}
	return err
}

// CalledOff reports that a wait ended because the move, hibernation, start
// or run being waited on was called off by the cluster. Why is the
// cluster's own reason.
type CalledOff struct {
	Machine string
	Doing   clusterpb.Doing
	Why     string
}

func (e *CalledOff) Error() string {
	return fmt.Sprintf("virtax: what was asked of machine %s was called off (%s): %s", e.Machine, e.Doing, e.Why)
}

// Failed reports that a disk or a point can never become ready. Why is the
// cluster's own reason.
type Failed struct {
	What string // "disk" or "point"
	ID   string
	Why  string
}

func (e *Failed) Error() string {
	return fmt.Sprintf("virtax: %s %s can never become ready: %s", e.What, e.ID, e.Why)
}

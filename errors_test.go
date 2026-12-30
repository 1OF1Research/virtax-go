package virtax

import (
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// A refusal arrives as a google.rpc.Status in the grpc-status-details-bin
// trailer, its details carrying one typed failure message. These tests
// pin the decoding against a status built exactly that way.
func TestFromErrorDecodesTypedFailure(t *testing.T) {
	st, err := status.New(codes.NotFound, "no such machine").WithDetails(
		&machinepb.NoSuchMachine{Machine: "mch_000000000000000000000"})
	if err != nil {
		t.Fatalf("building the test status: %v", err)
	}
	decoded, ok := FromError(st.Err())
	if !ok {
		t.Fatal("FromError did not take a gRPC refusal")
	}
	if decoded.Class != ClassMissing {
		t.Errorf("class = %v, want %v", decoded.Class, ClassMissing)
	}
	if decoded.FailureType != "virtax.machine.NoSuchMachine" {
		t.Errorf("failure type = %q, want virtax.machine.NoSuchMachine", decoded.FailureType)
	}
	failure, isNoSuch := decoded.Failure.(*machinepb.NoSuchMachine)
	if !isNoSuch {
		t.Fatalf("failure = %T, want *machinepb.NoSuchMachine", decoded.Failure)
	}
	if failure.GetMachine() != "mch_000000000000000000000" {
		t.Errorf("failure machine = %q", failure.GetMachine())
	}
	if decoded.Class.ExitCode() != 4 {
		t.Errorf("exit code = %d, want 4", decoded.Class.ExitCode())
	}
}

func TestClassMapping(t *testing.T) {
	cases := []struct {
		code  codes.Code
		class Class
		exit  int
	}{
		{codes.InvalidArgument, ClassInvalid, 2},
		{codes.PermissionDenied, ClassForbidden, 3},
		{codes.NotFound, ClassMissing, 4},
		{codes.AlreadyExists, ClassConflict, 5},
		{codes.FailedPrecondition, ClassConflict, 5},
		{codes.ResourceExhausted, ClassExhausted, 6},
		{codes.Unavailable, ClassUnavailable, 7},
		{codes.Internal, ClassOther, 1},
	}
	for _, tc := range cases {
		decoded, ok := FromError(status.Error(tc.code, "test"))
		if !ok {
			t.Fatalf("%v: not decoded", tc.code)
		}
		if decoded.Class != tc.class || decoded.Class.ExitCode() != tc.exit {
			t.Errorf("%v: class %v exit %d, want class %v exit %d",
				tc.code, decoded.Class, decoded.Class.ExitCode(), tc.class, tc.exit)
		}
	}
}

func TestFromErrorLeavesOtherErrors(t *testing.T) {
	if _, ok := FromError(errors.New("not a refusal")); ok {
		t.Error("FromError took a plain error")
	}
	if _, ok := FromError(nil); ok {
		t.Error("FromError took nil")
	}
}

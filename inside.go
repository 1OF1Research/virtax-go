package virtax

import (
	"context"
	"fmt"
	"io"

	controlinsidepb "github.com/1OF1Research/virtax-go/gen/virtax/control/inside"
)

// Inside is the Inside service: running commands in a machine and
// reading what they write. Exec is the collected form; Raw carries the
// streaming calls (Join, Tunnel, Logs, Call) for callers that need them.
type Inside struct {
	c   *Client
	raw controlinsidepb.InsideClient
}

// Raw is the generated Inside client.
func (s *Inside) Raw() controlinsidepb.InsideClient { return s.raw }

// ExecResult is what a command wrote and how it ended.
type ExecResult struct {
	Output []byte
	Errors []byte
	// Code is the command's exit code; it is set when the command ended
	// by exiting. Signal names the signal when it ended by one.
	Code   int32
	Signal string
	// Exited is false only when the stream ended without the command's
	// end being told (the call broke, or another caller took the command).
	Exited bool
}

func (r *ExecResult) setExited(exited *controlinsidepb.Exited) {
	r.Exited = true
	switch end := exited.GetExited().(type) {
	case *controlinsidepb.Exited_Code:
		r.Code = end.Code
	case *controlinsidepb.Exited_Signal:
		r.Signal = end.Signal
	}
}

// Exec runs a command in a machine to its end and collects what it
// wrote. For options — a working directory, an environment, a user, a
// terminal, a timeout — use ExecRun with a filled Exec message.
func (s *Inside) Exec(ctx context.Context, machine string, command ...string) (*ExecResult, error) {
	return s.ExecRun(ctx, machine, &controlinsidepb.Exec{Command: command})
}

// ExecRun runs the given Exec in a machine to its end.
func (s *Inside) ExecRun(ctx context.Context, machine string, exec *controlinsidepb.Exec) (*ExecResult, error) {
	stream, err := s.raw.Exec(ctx)
	if err != nil {
		return nil, fail(err)
	}
	start := &controlinsidepb.ExecRequest{Request: &controlinsidepb.ExecRequest_Start{Start: &controlinsidepb.ExecStart{
		Machine: machine,
		Exec:    exec,
	}}}
	if err := stream.Send(start); err != nil {
		return nil, fail(err)
	}
	if err := stream.CloseSend(); err != nil {
		return nil, fail(err)
	}
	result := &ExecResult{}
	for {
		written, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, fail(err)
		}
		switch part := written.GetWritten().(type) {
		case *controlinsidepb.Written_Output:
			result.Output = append(result.Output, part.Output...)
		case *controlinsidepb.Written_Errors:
			result.Errors = append(result.Errors, part.Errors...)
		case *controlinsidepb.Written_Exited:
			result.setExited(part.Exited)
		case *controlinsidepb.Written_Taken:
			return result, fmt.Errorf("virtax: the command in machine %s was taken by another caller", machine)
		}
	}
	if !result.Exited {
		return result, fmt.Errorf("virtax: the command in machine %s ended without its end being told", machine)
	}
	return result, nil
}

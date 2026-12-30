package virtax

import (
	"context"
	"io"

	controlfspb "github.com/1OF1Research/virtax-go/gen/virtax/control/fs"
)

// Fs is the Fs service: files inside a machine, read and written without
// a shell. Paths are the machine's own paths.
type Fs struct {
	c   *Client
	raw controlfspb.FsClient
}

// Raw is the generated Fs client.
func (s *Fs) Raw() controlfspb.FsClient { return s.raw }

// WriteFile writes data at path in a machine, replacing what is there.
// mode is the file's mode when one is given.
func (s *Fs) WriteFile(ctx context.Context, machine, path string, data []byte, mode *uint32) (*controlfspb.Entry, error) {
	stream, err := s.raw.Write(ctx)
	if err != nil {
		return nil, fail(err)
	}
	start := &controlfspb.WriteRequest{Request: &controlfspb.WriteRequest_Start{Start: &controlfspb.WriteStart{
		Machine: machine,
		Path:    []byte(path),
		Mode:    mode,
		Size:    ptr(uint64(len(data))),
	}}}
	if err := stream.Send(start); err != nil {
		return nil, fail(err)
	}
	const chunkSize = 64 * 1024
	for offset := 0; offset < len(data); offset += chunkSize {
		end := offset + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := &controlfspb.WriteRequest{Request: &controlfspb.WriteRequest_Chunk{Chunk: &controlfspb.Chunk{Bytes: data[offset:end]}}}
		if err := stream.Send(chunk); err != nil {
			return nil, fail(err)
		}
	}
	entry, err := stream.CloseAndRecv()
	if err != nil {
		return nil, fail(err)
	}
	return entry, nil
}

// ReadFile reads the whole file at path in a machine.
func (s *Fs) ReadFile(ctx context.Context, machine, path string) ([]byte, error) {
	stream, err := s.raw.Read(ctx, &controlfspb.ReadRequest{Machine: machine, Path: []byte(path)})
	if err != nil {
		return nil, fail(err)
	}
	var data []byte
	for {
		part, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fail(err)
		}
		if chunk, ok := part.GetRead().(*controlfspb.Read_Bytes); ok {
			data = append(data, chunk.Bytes...)
		}
	}
	return data, nil
}

// Stat reads what is at path in a machine.
func (s *Fs) Stat(ctx context.Context, machine, path string) (*controlfspb.Entry, error) {
	entry, err := s.raw.Stat(ctx, &controlfspb.StatRequest{Machine: machine, Path: []byte(path)})
	if err != nil {
		return nil, fail(err)
	}
	return entry, nil
}

// List reads the entries of the directory at path in a machine.
func (s *Fs) List(ctx context.Context, machine, path string) ([]*controlfspb.Entry, error) {
	stream, err := s.raw.List(ctx, &controlfspb.ListRequest{Machine: machine, Path: []byte(path)})
	if err != nil {
		return nil, fail(err)
	}
	var entries []*controlfspb.Entry
	for {
		entry, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fail(err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// Mkdir makes a directory at path in a machine.
func (s *Fs) Mkdir(ctx context.Context, machine, path string, mode *uint32) (*controlfspb.Entry, error) {
	entry, err := s.raw.Mkdir(ctx, &controlfspb.MkdirRequest{Machine: machine, Path: []byte(path), Mode: mode})
	if err != nil {
		return nil, fail(err)
	}
	return entry, nil
}

// Remove removes what is at path in a machine; recursive removes a
// directory with everything in it.
func (s *Fs) Remove(ctx context.Context, machine, path string, recursive bool) (*controlfspb.RemoveAnswer, error) {
	req := &controlfspb.RemoveRequest{Machine: machine, Path: []byte(path)}
	if recursive {
		req.Recursive = ptr(true)
	}
	answer, err := s.raw.Remove(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Rename moves what is at from to to in a machine.
func (s *Fs) Rename(ctx context.Context, machine, from, to string, overwrite bool) (*controlfspb.Entry, error) {
	req := &controlfspb.RenameRequest{Machine: machine, From: []byte(from), To: []byte(to)}
	if overwrite {
		req.Overwrite = ptr(true)
	}
	entry, err := s.raw.Rename(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return entry, nil
}

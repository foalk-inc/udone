package dev

import (
	"context"
	"sync"
)

var _ styleWatcher = (*fakeStyles)(nil)

// fakeStyles stands in for Tailwind in watch mode. With no steps it builds
// "/* tailwind of <file> */" once; with steps it reports each step sent, in
// order. With err, Watch fails at once, as when Tailwind cannot start.
type fakeStyles struct {
	steps chan step
	err   error

	mu    sync.Mutex
	polls []bool // the poll of each Watch
}

// step is a build of Tailwind: its CSS, or its error.
type step struct {
	css string
	err error
}

func (f *fakeStyles) Watch(ctx context.Context, file string, poll bool, built func(css []byte), failed func(error)) error {
	f.mu.Lock()
	f.polls = append(f.polls, poll)
	f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if f.steps == nil {
		built([]byte("/* tailwind of " + file + " */"))
		<-ctx.Done()
		return ctx.Err()
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case st := <-f.steps:
			if st.err != nil {
				failed(st.err)
			} else {
				built([]byte(st.css))
			}
		}
	}
}

func (f *fakeStyles) watched() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]bool(nil), f.polls...)
}

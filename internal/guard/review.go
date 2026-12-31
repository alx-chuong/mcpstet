package guard

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"time"
)

// Review is a page started for an app. Await must be called once.
type Review struct {
	word chan string
	done chan struct{}
	stop context.CancelFunc
}

// StartReview accepts no command, path, arguments or input from the app.
// Closing the input tells the review to finish, including any decision it
// has begun to write. The browser must not be in a job killed with the review.
func StartReview() (*Review, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, exe, "guard", "review", "--from-app")
	in, err := cmd.StdinPipe()
	if err != nil {
		stop()
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		stop()
		return nil, err
	}
	cmd.Cancel = in.Close
	cmd.WaitDelay = stopGrace
	if err := cmd.Start(); err != nil {
		stop()
		return nil, err
	}
	r := &Review{make(chan string, 1), make(chan struct{}), stop}
	go func() {
		defer close(r.done)
		defer stop()
		r.word <- reviewWord(out)
		out.Close()
		cmd.Wait()
	}()
	return r, nil
}

// Never copy even part of a link, error or other text into an answer.
func reviewWord(out io.Reader) string {
	line, err := bufio.NewReaderSize(out, 16).ReadSlice('\n')
	if err == nil {
		switch string(line) {
		case "open\n":
			return "open"
		case "nothing\n":
			return "nothing"
		}
	}
	return "failed"
}

// Await waits for the browser to trade its key, then keeps the review
// alive until the page closes or the app ends the session.
func (r *Review) Await(ctx context.Context) (string, <-chan struct{}) {
	return r.await(ctx, 30*time.Second)
}

func (r *Review) await(ctx context.Context, timeout time.Duration) (string, <-chan struct{}) {
	select {
	case word := <-r.word:
		if word == "open" && ctx.Err() == nil {
			go func() {
				select {
				case <-ctx.Done():
					r.stop()
				case <-r.done:
				}
			}()
			return word, r.done
		}
		r.stop()
		if word == "nothing" {
			return word, r.done
		}
	case <-ctx.Done():
		r.stop()
	case <-time.After(timeout):
		r.stop()
	}
	return "failed", r.done
}

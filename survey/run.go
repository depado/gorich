package survey

import (
	"context"
	"errors"
	"io"

	"github.com/depado/gorich/console"
	"github.com/depado/gorich/live"
)

// run drives the model from a key source, repainting on every key. Auto-refresh
// is off, so the input loop is the only writer to the model.
func run(ctx context.Context, c *console.Console, m *model, ks keySource) error {
	l := live.New(c, nil,
		live.WithGetRenderable(func() console.Renderable { return m }),
		live.WithAutoRefresh(false),
		live.WithTransient(false),
	)
	l.Start(ctx)
	defer l.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		k, err := ks.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return ErrAborted
			}
			return err
		}
		done, err := m.update(k)
		if err != nil {
			return err
		}
		l.Refresh()
		if done {
			return nil
		}
	}
}

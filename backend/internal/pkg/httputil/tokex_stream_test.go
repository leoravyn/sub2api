package httputil

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTokexStreamDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, disconnect := context.WithCancel(t.Context())
		defer disconnect()
		marked := WithTokexStreamDrain(client, true)
		parent := DetachUpstreamContext(DetachUpstreamContext(marked))
		stream, release := NewUpstreamAttemptContext(parent, 180*time.Second)
		defer release()
		other, releaseOther := NewUpstreamAttemptContext(DetachUpstreamContext(WithTokexStreamDrain(client, false)), 180*time.Second)
		defer releaseOther()
		time.Sleep(5 * time.Minute)
		require.NoError(t, stream.Err())
		disconnect()
		synctest.Wait()
		require.ErrorIs(t, marked.Err(), context.Canceled)
		require.NoError(t, stream.Err())
		retry, stop := NewUpstreamAttemptContext(parent, 180*time.Second)
		defer stop()
		require.ErrorIs(t, retry.Err(), context.Canceled)
		time.Sleep(2 * time.Second)
		synctest.Wait()
		require.ErrorIs(t, stream.Err(), context.Canceled)
		require.NoError(t, other.Err())
	})
}

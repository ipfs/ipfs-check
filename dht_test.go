package main

import (
	"context"
	"errors"
	"testing"
	"time"

	dhtpb "github.com/libp2p/go-libp2p-kad-dht/pb"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/stretchr/testify/require"
)

type failingWriteStream struct {
	network.Stream
	writeErr    error
	resetCalled bool
	closeCalled bool
}

func (s *failingWriteStream) Write(p []byte) (int, error) {
	return 0, s.writeErr
}

func (s *failingWriteStream) Reset() error {
	s.resetCalled = true
	return nil
}

func (s *failingWriteStream) Close() error {
	s.closeCalled = true
	return nil
}

type mockStreamHost struct {
	host.Host
	stream network.Stream
}

func (h *mockStreamHost) NewStream(ctx context.Context, p peer.ID, pids ...protocol.ID) (network.Stream, error) {
	return h.stream, nil
}

func TestDHTMsgSenderSendRequestResetsStreamOnWriteError(t *testing.T) {
	writeErr := errors.New("write failed")
	stream := &failingWriteStream{writeErr: writeErr}
	ms := &dhtMsgSender{
		h:         &mockStreamHost{stream: stream},
		protocols: []protocol.ID{"/ipfs/kad/1.0.0"},
		timeout:   time.Second,
	}

	msg, err := ms.SendRequest(context.Background(), peer.ID("test-peer"), &dhtpb.Message{})
	require.Nil(t, msg)
	require.ErrorIs(t, err, writeErr)
	require.True(t, stream.resetCalled, "stream should be reset when WriteMsg fails")
}

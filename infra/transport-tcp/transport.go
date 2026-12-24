package transporttcp

import (
	"encoding/gob"
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/tudorhulban/analytics77/infra/datacenter"
	"github.com/tudorhulban/analytics77/services/sgeo"
	"github.com/tudorhulban/analytics77/services/slogging"
	"github.com/tudorhulban/analytics77/shared"
	"github.com/tudorhulban/arenalog"
	"github.com/tudorhulban/hxhelpers"
	"github.com/tudorhulban/hxhelpers/piers"
)

// TransportTCP provides a socket for messages.
// Messages are decoded and passed to the datacenter.
type TransportTCP struct {
	listener net.Listener

	serviceLogging *slogging.ServiceLogging
	serviceGeo     *sgeo.ServiceGeo

	logContext *arenalog.LogContext
	Datacenter *datacenter.DataCenter

	wgHandleConnection sync.WaitGroup
}

type PiersNewTransportTCP struct {
	ServiceLogging *slogging.ServiceLogging
	ServiceGeo     *sgeo.ServiceGeo
	Datacenter     *datacenter.DataCenter
}

func NewTransportTCP(l net.Listener, dependencies *PiersNewTransportTCP) (*TransportTCP, error) {
	if errValidate := piers.ValidateDependencies(dependencies); errValidate != nil {
		return nil,
			errValidate
	}

	logContext := arenalog.
		NewLogContext(dependencies.ServiceLogging.Logger).
		WithRoot("transport", "TCP")

	return &TransportTCP{
			listener: l,

			serviceLogging: dependencies.ServiceLogging,
			serviceGeo:     dependencies.ServiceGeo,

			logContext: logContext,
			Datacenter: dependencies.Datacenter,
		},
		nil
}

func (s *TransportTCP) ListeningAddress() string {
	return s.listener.Addr().String()
}

func (s *TransportTCP) handleConnection(conn net.Conn) {
	defer s.wgHandleConnection.Done()
	defer conn.Close()

	// Create decoder for this specific payload.
	decoder := gob.NewDecoder(conn)

	var batch shared.Requests

	// Expect exactly ONE decode operation.
	if errDecode := decoder.Decode(&batch); errDecode != nil {
		s.logContext.Print(
			fmt.Sprintf(
				"failed to decode payload from %s: %s\n",

				conn.RemoteAddr(),
				errDecode.Error(),
			),
		)

		return // Exit immediately, defer handles the connection close
	}

	s.logContext.Print(
		fmt.Sprintf(
			"received %d request(s) from %s",

			len(batch),
			conn.RemoteAddr(),
		),
	)

	// Process the received data.
	errsValidationEvents, errsProcessEvents := s.Datacenter.RecordEvents(
		batch,
		s.serviceGeo,
	)
	if len(errsValidationEvents) > 0 {
		s.logContext.Print(
			fmt.Sprintf(
				"handleConnection - validation error(s)(%d) from %s: %v",

				len(errsValidationEvents),
				conn.RemoteAddr(),
				errsValidationEvents,
			),
		)

		return
	}

	if len(errsProcessEvents) > 0 {
		s.logContext.Print(
			fmt.Sprintf(
				"handleConnection - processing error(s)(%d) from %s: %v",

				len(errsProcessEvents),
				conn.RemoteAddr(),
				errsProcessEvents,
			),
		)
	}

	s.logContext.Print(
		fmt.Sprintf(
			"processed with no errors %d request(s) from %s",

			len(batch),
			conn.RemoteAddr(),
		),
	)
}

func (s *TransportTCP) Start() error {
	s.logContext.Print(
		hxhelpers.Sprintf(
			"TCP transport started, listening on %s",
			s.listener.Addr().String()),
	)

	for {
		conn, errAccept := s.listener.Accept()
		if errAccept != nil {
			// When s.listener.Close() is called,
			// Accept() instantly wakes up and returns net.ErrClosed
			if errors.Is(errAccept, net.ErrClosed) {
				return nil // Clean, graceful shutdown
			}

			return errAccept
		}

		s.wgHandleConnection.Add(1)

		go s.handleConnection(conn)
	}
}

func (s *TransportTCP) Stop() {
	s.logContext.Print(
		"TCP transport stopping ...",
	)

	_ = s.listener.Close()

	s.wgHandleConnection.Wait() // Waits for active connections to finish processing
}

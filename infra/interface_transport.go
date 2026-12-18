package infra

type ITransport interface {
	ListeningAddress() string
}

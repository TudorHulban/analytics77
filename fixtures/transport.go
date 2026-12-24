package fixtures

type FixtureTransport struct {
	listeningAddress string
}

func NewFixtureTransport(listeningAddress string) FixtureTransport {
	return FixtureTransport{
		listeningAddress: listeningAddress,
	}
}

func (fix FixtureTransport) ListeningAddress() string {
	return fix.listeningAddress
}

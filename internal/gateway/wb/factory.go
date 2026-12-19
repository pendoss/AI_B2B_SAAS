package wb

import "net/http"

// Factory создаёт клиентов WB для разных продавцов (паттерн «Фабрика»).
// Общие для всех клиентов зависимости — HTTP-клиент с трейсингом и опции —
// задаются один раз при сборке сервиса; токен и песочница — на каждый вызов New.
type Factory struct {
	http *http.Client
	opts []Option
}

func NewFactory(httpClient *http.Client, opts ...Option) *Factory {
	return &Factory{http: httpClient, opts: opts}
}

// New — клиент одного продавца.
func (f *Factory) New(token string, sandbox bool) *Client {
	return NewClient(f.http, token, sandbox, f.opts...)
}

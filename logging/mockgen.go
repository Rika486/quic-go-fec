package logging

//go:generate sh -c "mockgen -package logging -self_package github.com/Rika486/quic-go-fec/logging -destination mock_connection_tracer_test.go github.com/Rika486/quic-go-fec/logging ConnectionTracer && goimports -w mock_connection_tracer_test.go"
//go:generate sh -c "mockgen -package logging -self_package github.com/Rika486/quic-go-fec/logging -destination mock_tracer_test.go github.com/Rika486/quic-go-fec/logging Tracer && goimports -w mock_tracer_test.go"

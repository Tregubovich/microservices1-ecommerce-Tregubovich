module github.com/igoroutine-courses/microservices.ecommerce.loms

go 1.25.0

require (
	github.com/caarlos0/env/v10 v10.0.0
	go.uber.org/zap v1.27.1
)

require (
	github.com/stretchr/testify v1.11.1 // indirect
	go.uber.org/multierr v1.10.0 // indirect
)

replace github.com/igoroutine-courses/microservices.ecommerce.pkg => ../pkg

package loms

type (
	lomsService interface {
		// TODO
	}
)

type lomsServer struct {
	lomsService lomsService
}

func NewLomsServer(lomsService lomsService) *lomsServer {
	return &lomsServer{
		lomsService: lomsService,
	}
}

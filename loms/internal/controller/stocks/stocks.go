package stocks

type (
	stocksService interface {
		// TODO
	}
)

type stocksServer struct {
	stocksService stocksService
}

func NewStocksServer(stocksService stocksService) *stocksServer {
	return &stocksServer{
		stocksService: stocksService,
	}
}

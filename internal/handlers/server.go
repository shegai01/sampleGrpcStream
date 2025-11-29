package handlers

import (
	"time"

	"github.com/shegai01/sampleGrpcStream/internal/proto"
)

type Server struct {
	proto.UnimplementedProductsServer
	Products []*proto.Product
}

func NewProductsServer() Server {
	s := Server{}

	s.Products = []*proto.Product{
		{
			Price:    1000,
			Name:     "Iphone 12",
			Category: "smartphone",
		},
		{
			Price:    800,
			Name:     "mackbook air",
			Category: "smartphone",
		},
		{
			Price:    1200,
			Name:     "mackbook",
			Category: "laptop",
		},
		{
			Price:    1200,
			Name:     "Iphone 17",
			Category: "smartphone",
		},
		{
			Price:    999,
			Name:     "galaxy s23 ultra",
			Category: "smartphone",
		},
		{
			Price:    1200,
			Name:     "galaxy s26 ultra",
			Category: "smartphone",
		},
	}

	return s
}

func (s Server) GetProducts(proto *proto.Filter, stream proto.Products_GetProductsServer) error {
	for _, p := range s.Products {
		if p.Category == proto.Category {
			err := stream.Send(p)
			if err != nil {
				return err
			}

			time.Sleep(time.Second * 1)
		}
	}

	return nil
}

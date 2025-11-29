package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/shegai01/sampleGrpcStream/internal/proto"
	"google.golang.org/grpc"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	conn, err := grpc.DialContext(ctx, "localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		return
	}

	defer func() {
		conn.Close()
		defer cancel()
	}()

	pc := proto.NewProductsClient(conn)

	filter := &proto.Filter{
		Category: "smartphone",
	}

	productSt, err := pc.GetProducts(ctx, filter)
	if err != nil {
		return
	}

	for {
		product, err := productSt.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return
		}

		fmt.Println(product)

	}
}

package main

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	pb "github.com/anjy7/grpc-go/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./client \"buy milk\"")
	}
	text := os.Args[1]

	conn, err := grpc.NewClient(
		"localhost:40000",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("client: %v", err)
	}
	defer conn.Close()

	c := pb.NewTodoClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	created, err := c.CreateTodo(ctx, &pb.TodoItem{Id: -1, Text: text})
	if err != nil {
		log.Fatalf("CreateTodo: %v", err)
	}
	log.Printf("created: id=%d text=%q", created.GetId(), created.GetText())

	// list, err := c.ReadTodos(ctx, &pb.VoidNoParam{})
	// if err != nil {
	// 	log.Fatalf("ReadTodos: %v", err)
	// }
	// for _, item := range list.GetItems() {
	// 	log.Printf("  item: id=%d text=%q", item.GetId(), item.GetText())
	// }
	stream, err := c.ReadTodosStream(ctx, &pb.VoidNoParam{})
	if err != nil {
		log.Fatalf("ReadTodosStream: %v", err)
	}

	for {
		item, err := stream.Recv()
		if err == io.EOF {
			break // server closed stream normally (JS "end" event)
		}
		if err != nil {
			log.Fatalf("Recv: %v", err)
		}
		log.Printf("  streamed: id=%d text=%q", item.GetId(), item.GetText())
	}
	log.Println("stream done")
}

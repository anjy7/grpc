package main

import (
	"context"
	"log"
	"net"
	"sync"

	pb "github.com/anjy7/grpc-go/proto"
	"google.golang.org/grpc"
)

type todoServer struct {
	pb.UnimplementedTodoServer // embed by value, not *pointer
	mu                         sync.Mutex
	todos                      []*pb.TodoItem
}

func (s *todoServer) CreateTodo(_ context.Context, req *pb.TodoItem) (*pb.TodoItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := &pb.TodoItem{
		Id:   int32(len(s.todos) + 1),
		Text: req.GetText(),
	}
	s.todos = append(s.todos, item)
	return item, nil
}

func (s *todoServer) ReadTodos(_ context.Context, _ *pb.VoidNoParam) (*pb.TodoItems, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]*pb.TodoItem, len(s.todos))
	copy(out, s.todos)
	return &pb.TodoItems{Items: out}, nil
}

func (s *todoServer) ReadTodosStream(_ *pb.VoidNoParam, stream grpc.ServerStreamingServer[pb.TodoItem]) error {
	s.mu.Lock()
	out := make([]*pb.TodoItem, len(s.todos))
	copy(out, s.todos)
	s.mu.Unlock()

	for _, item := range out {
		if err := stream.Send(item); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":40000")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterTodoServer(s, &todoServer{})

	log.Println("todo server on :40000")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
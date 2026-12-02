package main

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"io"
	"net"
	pb "practice7/proto"
	"testing"
	"time"
)

func TestProcessingPipeline(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	pb.RegisterMediaServiceServer(server, newService())
	go server.Serve(listener)
	t.Cleanup(func() { server.Stop(); listener.Close() })
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewMediaServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	created, err := client.SubmitJob(ctx, &pb.ProcessMediaRequest{ClientId: "test", Filename: "image.png", TargetFormat: pb.MediaFormat_MEDIA_FORMAT_WEBP, QualityLevel: 80})
	if err != nil || created.GetStatus() != "QUEUED" || created.GetJobId() == "" {
		t.Fatalf("submit: %v %v", created, err)
	}
	req := &pb.GetJobStatusRequest{JobId: created.GetJobId()}
	initial, err := client.GetJobStatus(ctx, req)
	if err != nil || initial.GetProgressPercent() != 0 || initial.GetStatus() != "QUEUED" {
		t.Fatalf("initial: %v %v", initial, err)
	}
	stream, err := client.TrackProgress(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []int32{25, 50, 75, 100} {
		update, err := stream.Recv()
		if err != nil || update.GetProgressPercent() != want || update.GetIsCompleted() != (want == 100) {
			t.Fatalf("progress %d: %v %v", want, update, err)
		}
	}
	if _, err := stream.Recv(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
	final, err := client.GetJobStatus(ctx, req)
	if err != nil || final.GetStatus() != "COMPLETED" || final.GetProgressPercent() != 100 || final.GetCompletedAt() == 0 {
		t.Fatalf("final: %v %v", final, err)
	}
	if _, err := client.GetJobStatus(ctx, &pb.GetJobStatusRequest{JobId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound: %v", err)
	}
	if _, err := client.SubmitJob(ctx, &pb.ProcessMediaRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument: %v", err)
	}
}

func TestCancellation(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	pb.RegisterMediaServiceServer(server, newService())
	go server.Serve(listener)
	defer server.Stop()
	defer listener.Close()
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewMediaServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	job, err := client.SubmitJob(ctx, &pb.ProcessMediaRequest{ClientId: "test", Filename: "a.png", TargetFormat: pb.MediaFormat_MEDIA_FORMAT_PNG, QualityLevel: 50})
	if err != nil {
		t.Fatal(err)
	}
	req := &pb.GetJobStatusRequest{JobId: job.GetJobId()}
	streamCtx, stop := context.WithCancel(ctx)
	defer stop()
	stream, err := client.TrackProgress(streamCtx, req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = stream.Recv(); err != nil {
		t.Fatal(err)
	}
	stop()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		current, err := client.GetJobStatus(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		if current.GetStatus() == "CANCELED" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job did not cancel")
}

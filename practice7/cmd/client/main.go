package main

import (
	"context"
	"flag"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"io"
	"log"
	pb "practice7/proto"
	"time"
)

func main() {
	mode := flag.String("mode", "full", "full, submit, status, or track")
	id := flag.String("id", "", "job ID")
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewMediaServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	fmt.Println("=== Media Processing Service CLI Client ===")
	if *mode == "full" || *mode == "submit" {
		response, err := client.SubmitJob(ctx, &pb.ProcessMediaRequest{ClientId: "desktop-client", Filename: "sample_video.mov", TargetFormat: pb.MediaFormat_MEDIA_FORMAT_MP4, QualityLevel: 85})
		if err != nil {
			log.Fatal(err)
		}
		*id = response.GetJobId()
		fmt.Printf("[SUBMIT] Job ID: %s\nInitial status: %s\nCreated at: %s\n", *id, response.GetStatus(), time.Unix(response.GetCreatedAt(), 0).Format(time.RFC3339))
		if *mode == "submit" {
			return
		}
	}
	if *mode == "full" || *mode == "track" {
		fmt.Println("[STREAM] Tracking progress...")
		stream, err := client.TrackProgress(ctx, &pb.GetJobStatusRequest{JobId: *id})
		if err != nil {
			log.Fatal(err)
		}
		for {
			update, err := stream.Recv()
			if err == io.EOF {
				fmt.Println("[STREAM] EOF: stream finished")
				break
			}
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("[%d%%] %s\n", update.GetProgressPercent(), update.GetCurrentStage())
		}
	}
	if *mode == "full" || *mode == "status" || *mode == "track" {
		result, err := client.GetJobStatus(ctx, &pb.GetJobStatusRequest{JobId: *id})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("[STATUS] Job ID: %s\nCurrent status: %s\nProgress: %d%%\n", result.GetJobId(), result.GetStatus(), result.GetProgressPercent())
		if result.GetCompletedAt() != 0 {
			fmt.Printf("Completed at: %s\n", time.Unix(result.GetCompletedAt(), 0).Format(time.RFC3339))
		}
	} else if *mode != "submit" {
		log.Fatal("Unknown mode")
	}
}

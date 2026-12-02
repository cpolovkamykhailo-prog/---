package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	mediapb "media-service/proto"
)

const serverAddr = "localhost:50051"

func main() {
	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to %s: %v", serverAddr, err)
	}
	defer conn.Close()

	client := mediapb.NewMediaServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fmt.Println("=== Media Processing Service CLI Client (Рівень 1) ===")

	fmt.Println("\n[Step 1] Submitting a new media processing job...")
	submitResp, err := client.SubmitJob(ctx, &mediapb.ProcessMediaRequest{
		ClientId:     "cli-client-01",
		Filename:     "input_video.mov",
		TargetFormat: mediapb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 80,
	})
	if err != nil {
		log.Fatalf("[ERROR] SubmitJob failed: %v", err)
	}
	fmt.Printf("[SUCCESS] Job created:\n  - Job ID:   %s\n  - Status:   %s\n  - CreatedAt: %s\n",
		submitResp.GetJobId(), submitResp.GetStatus(), time.Unix(submitResp.GetCreatedAt(), 0).Format(time.DateTime))

	fmt.Println("\n[Step 2] Checking job status via GetJobStatus...")
	statusResp, err := client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{JobId: submitResp.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] GetJobStatus failed: %v", err)
	}
	fmt.Printf("[SUCCESS] Current job state:\n  - Job ID:   %s\n  - Status:   %s\n  - Progress: %d%%\n",
		statusResp.GetJobId(), statusResp.GetStatus(), statusResp.GetProgressPercent())

	fmt.Println("\n[Step 3] Checking status of a non-existent job (expects NotFound)...")
	_, err = client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{JobId: "does-not-exist"})
	if err != nil {
		fmt.Printf("[EXPECTED ERROR] %v\n", err)
	} else {
		fmt.Println("[UNEXPECTED] Server did not return an error for an unknown job id")
	}

	fmt.Println("\n=== Client run finished ===")
}

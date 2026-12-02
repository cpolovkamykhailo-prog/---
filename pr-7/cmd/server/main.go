package main

import (
	"context"
	"log"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediapb "media-service/proto"
)

const listenAddr = ":50051"

type job struct {
	jobID           string
	filename        string
	targetFormat    mediapb.MediaFormat
	status          string
	progressPercent int32
	createdAt       int64
	completedAt     int64
}

type mediaServer struct {
	mediapb.UnimplementedMediaServiceServer

	mu   sync.RWMutex
	jobs map[string]*job
}

func newMediaServer() *mediaServer {
	return &mediaServer{jobs: make(map[string]*job)}
}

func (s *mediaServer) SubmitJob(_ context.Context, req *mediapb.ProcessMediaRequest) (*mediapb.JobResponse, error) {
	now := time.Now()
	newJob := &job{
		jobID:        uuid.NewString(),
		filename:     req.GetFilename(),
		targetFormat: req.GetTargetFormat(),
		status:       "QUEUED",
		createdAt:    now.Unix(),
	}

	s.mu.Lock()
	s.jobs[newJob.jobID] = newJob
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=%s",
		newJob.jobID, newJob.filename, newJob.targetFormat, newJob.status)

	return &mediapb.JobResponse{
		JobId:     newJob.jobID,
		Status:    newJob.status,
		CreatedAt: newJob.createdAt,
	}, nil
}

func (s *mediaServer) GetJobStatus(_ context.Context, req *mediapb.GetJobStatusRequest) (*mediapb.JobStatusResponse, error) {
	s.mu.RLock()
	foundJob, ok := s.jobs[req.GetJobId()]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "job %q not found", req.GetJobId())
	}

	return &mediapb.JobStatusResponse{
		JobId:           foundJob.jobID,
		Status:          foundJob.status,
		ProgressPercent: foundJob.progressPercent,
		CompletedAt:     foundJob.completedAt,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", listenAddr, err)
	}

	grpcServer := grpc.NewServer()
	mediapb.RegisterMediaServiceServer(grpcServer, newMediaServer())

	log.Printf("[SERVER] Starting Media Processing gRPC service on %s...", listenAddr)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

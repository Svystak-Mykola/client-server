package main

import (
	"context"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	pb "practice7/proto"
	"strings"
	"sync"
	"time"
)

type job struct {
	id        string
	state     string
	progress  int32
	completed int64
	active    bool
}

type service struct {
	pb.UnimplementedMediaServiceServer
	mu   sync.RWMutex
	jobs map[string]*job
}

func newService() *service { return &service{jobs: make(map[string]*job)} }

func (s *service) SubmitJob(ctx context.Context, req *pb.ProcessMediaRequest) (*pb.JobResponse, error) {
	if strings.TrimSpace(req.GetClientId()) == "" || strings.TrimSpace(req.GetFilename()) == "" || req.GetTargetFormat() < pb.MediaFormat_MEDIA_FORMAT_PNG || req.GetTargetFormat() > pb.MediaFormat_MEDIA_FORMAT_MP4 || req.GetQualityLevel() < 1 || req.GetQualityLevel() > 100 {
		return nil, status.Error(codes.InvalidArgument, "Client, filename, supported format and quality 1-100 are required")
	}
	id := uuid.NewString()
	now := time.Now().Unix()
	s.mu.Lock()
	s.jobs[id] = &job{id: id, state: "QUEUED"}
	s.mu.Unlock()
	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=QUEUED", id, req.GetFilename(), req.GetTargetFormat())
	return &pb.JobResponse{JobId: id, Status: "QUEUED", CreatedAt: now}, nil
}

func (s *service) GetJobStatus(ctx context.Context, req *pb.GetJobStatusRequest) (*pb.JobStatusResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[req.GetJobId()]
	if !ok {
		return nil, status.Error(codes.NotFound, "Job not found")
	}
	return &pb.JobStatusResponse{JobId: j.id, Status: j.state, ProgressPercent: j.progress, CompletedAt: j.completed}, nil
}

func (s *service) TrackProgress(req *pb.GetJobStatusRequest, stream pb.MediaService_TrackProgressServer) error {
	id := req.GetJobId()
	s.mu.Lock()
	j, ok := s.jobs[id]
	if !ok {
		s.mu.Unlock()
		return status.Error(codes.NotFound, "Job not found")
	}
	if j.active {
		s.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "Job is already being processed")
	}
	if j.state == "COMPLETED" {
		s.mu.Unlock()
		return stream.Send(&pb.ProgressUpdate{JobId: id, CurrentStage: "Processing complete", ProgressPercent: 100, IsCompleted: true})
	}
	j.active = true
	j.state = "PROCESSING"
	start := int(j.progress / 25)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		j.active = false
		if j.state != "COMPLETED" {
			j.state = "CANCELED"
		}
		s.mu.Unlock()
	}()
	stages := []string{"Reading file metadata", "Converting media content", "Applying quality settings", "Processing complete"}
	log.Printf("[STREAM] Tracking JobID=%s", id)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for i := start; i < len(stages); i++ {
		select {
		case <-stream.Context().Done():
			log.Printf("[STREAM] Tracking canceled: JobID=%s", id)
			return status.FromContextError(stream.Context().Err()).Err()
		case <-ticker.C:
		}
		if err := stream.Context().Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		percent := int32((i + 1) * 25)
		update := &pb.ProgressUpdate{JobId: id, CurrentStage: stages[i], ProgressPercent: percent, IsCompleted: percent == 100}
		s.mu.Lock()
		j.progress = percent
		if percent == 100 {
			j.state = "COMPLETED"
			j.completed = time.Now().Unix()
		}
		s.mu.Unlock()
		if err := stream.Send(update); err != nil {
			return err
		}
		log.Printf("[STREAM] JobID=%s -> %s (%d%%)", id, stages[i], percent)
	}
	log.Printf("[STREAM] Finished JobID=%s", id)
	return nil
}

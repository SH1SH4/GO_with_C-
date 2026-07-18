package task

import (
	"context"
	"fmt"

	pb "GO_with_C++/internal/controller/grpc/proto"
	"GO_with_C++/internal/entity"
	"GO_with_C++/internal/repo"

	"google.golang.org/protobuf/types/known/emptypb"
)

// UseCase -.
type UseCase struct {
	repo repo.TaskRepo
	grpc pb.EngineServiceClient
}

// New -.
func New(r *repo.TaskRepo, grpc *pb.EngineServiceClient) *UseCase {
	return &UseCase{repo: *r, grpc: *grpc}
}

func (uc *UseCase) Get(ctx context.Context, taskID string) (entity.Task, error) {
	task, err := uc.repo.GetByID(ctx, taskID)
	if err != nil {
		return entity.Task{}, fmt.Errorf("TaskUseCase - Get - uc.repo.GetByID: %w", err)
	}

	return task, nil
}

func (uc *UseCase) Take(ctx context.Context) (*pb.StatusResponse, error) {
	resp, err := uc.grpc.GetStatus(ctx, &emptypb.Empty{})
	return resp, err
}

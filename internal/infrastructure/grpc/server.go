package pb

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"vectorako-svc-comments/internal/application"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/infrastructure/persistence"
)

type Server struct {
	UnimplementedCommentServiceServer

	createService application.CreateService
	updateService application.UpdateService
	deleteService application.DeleteService
	getService    application.GetService
	listService   application.ListService
}

func NewServer(
	createService application.CreateService,
	updateService application.UpdateService,
	deleteService application.DeleteService,
	getService application.GetService,
	listService application.ListService,
) *Server {
	return &Server{
		createService: createService,
		updateService: updateService,
		deleteService: deleteService,
		getService:    getService,
		listService:   listService,
	}
}

func (s *Server) Create(ctx context.Context, req *CreateCommentRequest) (*CreateCommentResponse, error) {
	if err := s.createService.Do(req.GetId(), req.GetResource(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &CreateCommentResponse{Comment: commentToProto(model)}, nil
}

func (s *Server) Update(ctx context.Context, req *UpdateCommentRequest) (*UpdateCommentResponse, error) {
	if err := s.updateService.Do(req.GetId(), req.GetResource(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &UpdateCommentResponse{Comment: commentToProto(model)}, nil
}

func (s *Server) Delete(ctx context.Context, req *DeleteCommentRequest) (*DeleteCommentResponse, error) {
	if err := s.deleteService.Do(req.GetId()); err != nil {
		return nil, grpcError(err)
	}
	return &DeleteCommentResponse{Deleted: true}, nil
}

func (s *Server) Get(ctx context.Context, req *GetCommentRequest) (*GetCommentResponse, error) {
	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &GetCommentResponse{Comment: commentToProto(model)}, nil
}

func (s *Server) List(ctx context.Context, req *ListCommentsRequest) (*ListCommentsResponse, error) {
	items, err := s.listService.Do()
	if err != nil {
		return nil, grpcError(err)
	}

	response := &ListCommentsResponse{Comments: make([]*Comment, 0, len(items))}
	for _, item := range items {
		response.Comments = append(response.Comments, commentToProto(item))
	}
	return response, nil
}

func commentToProto(model models.Comment) *Comment {
	return &Comment{
		Id:          model.Id,
		Resource:    model.Resource,
		Description: model.Description,
		Tags:        model.Tags,
		CreatedAt:   timestamppb.New(model.CreatedAt),
		UpdatedAt:   timestamppb.New(model.UpdatedAt),
	}
}

func grpcError(err error) error {
	if errors.Is(err, persistence.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.InvalidArgument, err.Error())
}

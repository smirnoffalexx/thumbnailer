package grpc_server

import (
	"bytes"
	"context"
	"image/png"
	"io"

	grpc_thumbnailer "thumbnailer/internal/handlers/grpc_server/proto/gen"

	thumbnailer "github.com/bakape/thumbnailer/v2"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

type ThumbnailerGrpcServer struct {
	grpc_thumbnailer.UnimplementedThumbnailServiceServer
	Logger zerolog.Logger
	Server *grpc.Server
}

func NewServer(logger zerolog.Logger) (*ThumbnailerGrpcServer, error) {
	server := ThumbnailerGrpcServer{
		Logger: logger,
		Server: grpc.NewServer(),
	}

	grpc_thumbnailer.RegisterThumbnailServiceServer(server.Server, &server)

	return &server, nil
}

func (s *ThumbnailerGrpcServer) GenerateThumbnail(
	ctx context.Context,
	req *grpc_thumbnailer.ThumbnailRequest,
) (*grpc_thumbnailer.ThumbnailResponse, error) {
	opts := thumbnailer.Options{
		ThumbDims: thumbnailer.Dims{
			Width:  400,
			Height: 200,
		},
	}

	reader := bytes.NewReader(req.Content)
	var readSeeker io.ReadSeeker = reader

	_, thumbnail, err := thumbnailer.Process(readSeeker, opts)

	if err != nil {
		return nil, err
	}

	buff := new(bytes.Buffer)

	err = png.Encode(buff, thumbnail)
	if err != nil {
		return nil, err
	}

	return &grpc_thumbnailer.ThumbnailResponse{
		Thumbnail: buff.Bytes(),
	}, nil
}

package livekit

import (
	"context"
	"os"
	"strings"

	"github.com/livekit/protocol/auth"
	lksdk "github.com/livekit/server-sdk-go"
	"github.com/livekit/protocol/livekit"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

var (
	roomService *lksdk.RoomServiceClient
	apiKey      string
	apiSecret   string
	url         string
)

func Init() error {
	url = os.Getenv("LIVEKIT_URL")
	apiKey = os.Getenv("LIVEKIT_API_KEY")
	apiSecret = os.Getenv("LIVEKIT_API_SECRET")

	var missing []string
	if url == "" {
		missing = append(missing, "LIVEKIT_URL")
	}
	if apiKey == "" {
		missing = append(missing, "LIVEKIT_API_KEY")
	}
	if apiSecret == "" {
		missing = append(missing, "LIVEKIT_API_SECRET")
	}

	if len(missing) > 0 {
		log4v.WithField("missing_vars", strings.Join(missing, ", ")).Fatal("LiveKit initialization failed: missing required environment variables")
	}

	roomService = lksdk.NewRoomServiceClient(url, apiKey, apiSecret)

	log4v.Info("LiveKit client initialized successfully")
	return nil
}

func GetRoomService() *lksdk.RoomServiceClient {
	return roomService
}

func GetURL() string {
	return url
}

func CreateAccessToken(identity, roomName string) (*auth.AccessToken, error) {
	at := auth.NewAccessToken(apiKey, apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     roomName,
	}
	at.AddGrant(grant).
		SetIdentity(identity)

	return at, nil
}

func DeleteRoom(ctx context.Context, roomName string) error {
	roomService := GetRoomService()
	if roomService == nil {
		log4v.Error("LiveKit room service not initialized")
		return nil
	}

	_, err := roomService.DeleteRoom(ctx, &livekit.DeleteRoomRequest{
		Room: roomName,
	})
	if err != nil {
		// LiveKit returns "not_found" if the room is already gone; treat as success to keep logs clean.
		if strings.Contains(err.Error(), "not_found") || strings.Contains(err.Error(), "requested room does not exist") {
			log4v.WithField("room", roomName).Debug("LiveKit room already deleted")
			return nil
		}
		log4v.WithError(err).WithField("room", roomName).Error("Failed to delete LiveKit room")
		return err
	}

	log4v.WithField("room", roomName).Info("LiveKit room deleted successfully")
	return nil
}

func UpdateRoomMetadata(ctx context.Context, roomName string, metadata string) error {
	roomService := GetRoomService()
	if roomService == nil {
		log4v.Error("LiveKit room service not initialized")
		return nil
	}

	_, err := roomService.UpdateRoomMetadata(ctx, &livekit.UpdateRoomMetadataRequest{
		Room:     roomName,
		Metadata: metadata,
	})
	if err != nil {
		log4v.WithError(err).WithField("room", roomName).Error("Failed to update LiveKit room metadata")
		return err
	}

	log4v.WithField("room", roomName).Info("LiveKit room metadata updated successfully")
	return nil
}

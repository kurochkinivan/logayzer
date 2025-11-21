package analyze

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/satyrius/gonx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

// mapGonxEntryToLogEntry converts a gonx.Entry into a domain LogEntry.
func (a *AnalyzeLogsUseCase) mapGonxEntryToLogEntry(entry *gonx.Entry) (*entities.LogEntry, error) {
	remoteAddr, err := entry.Field("remote_addr")
	if err != nil {
		return nil, fmt.Errorf("failed to get remote_addr: %w", err)
	}

	remoteUser, err := entry.Field("remote_user")
	if err != nil {
		return nil, fmt.Errorf("failed to get remote_user: %w", err)
	}

	requestStr, err := entry.Field("request")
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}
	request, err := a.parseRequest(requestStr)
	if err != nil {
		return nil, err
	}

	statusStr, err := entry.Field("status")
	if err != nil {
		return nil, fmt.Errorf("failed to get status: %w", err)
	}
	status, err := strconv.Atoi(statusStr)
	if err != nil {
		return nil, fmt.Errorf("invalid status: %w", err)
	}

	bytesStr, err := entry.Field("body_bytes_sent")
	if err != nil {
		return nil, fmt.Errorf("failed to get body_bytes_sent: %w", err)
	}
	bytes, err := strconv.Atoi(bytesStr)
	if err != nil {
		return nil, fmt.Errorf("invalid body_bytes_sent: %w", err)
	}

	referer, err := entry.Field("http_referer")
	if err != nil {
		return nil, fmt.Errorf("failed to get http_referer: %w", err)
	}

	userAgent, err := entry.Field("http_user_agent")
	if err != nil {
		return nil, fmt.Errorf("failed to get http_user_agent: %w", err)
	}

	timeLocalStr, err := entry.Field("time_local")
	if err != nil {
		return nil, fmt.Errorf("failed to get time_local: %w", err)
	}
	logTime, err := time.Parse(a.nginxTimeLayout, timeLocalStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse time_local: %w", err)
	}

	return &entities.LogEntry{
		RemoteAddr:    remoteAddr,
		RemoteUser:    remoteUser,
		LogTime:       logTime,
		Request:       request,
		Status:        status,
		BodyBytesSent: bytes,
		HTTPReferer:   referer,
		HTTPUserAgent: userAgent,
	}, nil
}

// parseRequest splits the request string into method, resource, and protocol.
func (a *AnalyzeLogsUseCase) parseRequest(req string) (entities.Request, error) {
	req = strings.TrimSpace(req)
	parts := strings.Split(req, " ")
	if len(parts) != 3 {
		return entities.Request{}, fmt.Errorf("invalid request format: %q", req)
	}
	return entities.Request{
		Method:   strings.TrimSpace(parts[0]),
		Resource: strings.TrimSpace(parts[1]),
		Protocol: strings.TrimSpace(parts[2]),
	}, nil
}

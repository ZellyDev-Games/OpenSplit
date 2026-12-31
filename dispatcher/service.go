package dispatcher

import (
	"sync"

	"github.com/zellydev-games/opensplit/command"
	"github.com/zellydev-games/opensplit/dto"
	"github.com/zellydev-games/opensplit/logger"
)

const logModule = "dispatcher"

// FolderProvider opens application data folders in the platform's file browser.
type FolderProvider interface {
	OpenSplitFileDir()
	OpenSkinsDir()
}

// RepoProvider exposes repository operations needed by the dispatcher.
type RepoProvider interface {
	LoadSplitFile() (dto.SplitFile, error)
	SaveSplitFile(dto.SplitFile) error
	Export() error
}

// DispatchReply is sent in response to Dispatch
//
// Code greater than zero indicates an error situation
type DispatchReply struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// DispatchReceiver handles dispatched commands from the UI or autosplitter.
type DispatchReceiver interface {
	ReceiveDispatch(command.Command, *string) (DispatchReply, error)
}

// Service serializes command dispatches and forwards them to the active receiver.
type Service struct {
	mu             sync.Mutex
	receiver       DispatchReceiver
	folderProvider FolderProvider
	repo           RepoProvider
}

func NewService(receiver DispatchReceiver,
	folderProvider FolderProvider,
	repo RepoProvider,
) *Service {
	return &Service{
		receiver:       receiver,
		folderProvider: folderProvider,
		repo:           repo,
	}
}

// Dispatch forwards a command to the registered receiver.
func (s *Service) Dispatch(cmd command.Command, payload *string) (DispatchReply, error) {
	logger.Debugf(logModule, "dispatching cmd: %v", cmd)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.receiver.ReceiveDispatch(cmd, payload)
}

// OpenSplitFileFolder opens the configured split file directory.
func (s *Service) OpenSplitFileFolder() {
	logger.Debug(logModule, "opening split file folder")
	s.folderProvider.OpenSplitFileDir()
}

// OpenSkinsFolder opens the configured skins directory.
func (s *Service) OpenSkinsFolder() {
	logger.Debug(logModule, "opening skins folder")
	s.folderProvider.OpenSkinsDir()
}

// ExportSplitFile exports the currently loaded split file.
func (s *Service) ExportSplitFile(platform string) error {
	logger.Info(logModule, "exporting split file")
	err := s.repo.Export()
	if err != nil {
		logger.Errorf(logModule, "export failed: %v", err)
	}

	return err
}

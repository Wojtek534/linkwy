//go:build darwin || windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// downloadMu lets one save dialog finish before another opens.
var downloadMu sync.Mutex

func queueDownload(name string, data []byte) {
	go func() { // ends when the user saves or cancels; no HTTP request waits on a dialog
		downloadMu.Lock()
		defer downloadMu.Unlock()
		app := application.Get()
		path, err := app.Dialog.SaveFile().SetFilename(filepath.Base(name)).SetButtonText("Save").CanCreateDirectories(true).PromptForSingleSelection()
		if err == nil && path != "" {
			err = saveDownload(path, data)
		}
		if err != nil {
			logx.Error("the export could not be saved", logx.Err(err))
			app.Dialog.Error().SetTitle("Export could not be saved").SetMessage("Choose the export again and save it to a writable folder.").Show()
		}
	}()
}

// saveDownload publishes a complete, private file; a failed write leaves an existing destination intact.
func saveDownload(path string, data []byte) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".linkwy-export-*")
	if err != nil {
		return fmt.Errorf("creating export: %w", err)
	}
	defer func() {
		if removeErr := os.Remove(file.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("removing incomplete export: %w", removeErr))
		}
	}()
	_, writeErr := file.Write(data)
	err = errors.Join(writeErr, file.Close())
	if err != nil {
		return fmt.Errorf("writing export: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("saving export: %w", err)
	}
	return nil
}

package app

import (
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/irevle/loghertz/internal/audiofile"
	"github.com/ncruces/zenity"
)

const playbackRate = 48000

type song struct {
	name  string
	audio *audiofile.Audio
}

type loadResult struct {
	song *song
	err  error
}

// decodes file in bg
func load(name string, read func() ([]byte, error)) <-chan loadResult {
	done := make(chan loadResult, 1)
	go func() {
		data, err := read()
		if err != nil {
			done <- loadResult{err: err}
			return
		}
		decoded, err := audiofile.Decode(data)
		if err != nil {
			done <- loadResult{err: err}
			return
		}
		done <- loadResult{song: &song{name: displayName(name), audio: decoded}}
	}()
	return done
}

func loadPath(path string) (string, <-chan loadResult) {
	name := filepath.Base(path)
	return name, load(name, func() ([]byte, error) { return os.ReadFile(path) })
}

func loadDropped(files fs.FS) (string, <-chan loadResult, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return "", nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		return name, load(name, func() ([]byte, error) { return fs.ReadFile(files, name) }), nil
	}
	return "", nil, errors.New("drop a song, not a folder")
}

// songReader gives the player the samples as left, right, left, right. It reads
// them straight from the song, so there is no second copy in memory
type songReader struct {
	audio *audiofile.Audio
	pos   int64 // in bytes, with 4 per sample
}

func (r *songReader) size() int64 {
	return int64(len(r.audio.Left)) * 8
}

func (r *songReader) Read(p []byte) (int, error) {
	if r.pos >= r.size() {
		return 0, io.EOF
	}
	n := 0
	for n < len(p) && r.pos < r.size() {
		side := r.audio.Left
		if r.pos%8 >= 4 {
			side = r.audio.Right
		}
		bits := math.Float32bits(side[r.pos/8])
		p[n] = byte(bits >> (8 * (r.pos % 4)))
		n++
		r.pos++
	}
	return n, nil
}

func (r *songReader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += r.pos
	case io.SeekEnd:
		offset += r.size()
	}
	if offset < 0 {
		return 0, errors.New("can't go to before the start of the song")
	}
	r.pos = offset
	return offset, nil
}

func (s *song) newPlayer(context *audio.Context) (*audio.Player, error) {
	reader := &songReader{audio: s.audio}
	source := audio.ResampleReaderF32(reader, reader.size(), s.audio.SampleRate, playbackRate)
	return context.NewPlayerF32(source)
}

// pickResult is the file chosen in the open dialog. The path is empty if the
// dialog was canceled
type pickResult struct {
	path string
	err  error
}

// pickFile shows the system's open dialog in the background, so the song
// keeps playing while you look around
func pickFile() <-chan pickResult {
	done := make(chan pickResult, 1)
	go func() {
		path, err := zenity.SelectFile(
			zenity.Title("Open a song"),
			zenity.FileFilter{
				Name:     "Songs (WAV, FLAC, MP3)",
				Patterns: []string{"*.wav", "*.flac", "*.mp3"},
				CaseFold: true,
			},
		)
		if errors.Is(err, zenity.ErrCanceled) {
			err = nil
		}
		done <- pickResult{path: path, err: err}

	}()
	return done
}

// pick shows the open dialog, unless it is already open
func (a *App) pick() error {
	if a.picking == nil {
		a.picking = pickFile()
	}
	return nil
}

// updatePicking picks up the file chosen in the open dialog
func (a *App) updatePicking() {
	select {
	case result := <-a.picking:
		a.picking = nil
		if result.err != nil {
			a.show("Could not show the open dialog: " + result.err.Error())
		} else if result.path != "" {
			a.open(result.path)
		}
	default:
		// The dialog is still open, or was never opened.
	}
}

func (a *App) open(path string) {
	name, loading := loadPath(path)
	a.loading = loading
	a.message = "Loading " + displayName(name) + "..."
}

// updateLoading starts loading dropped files and picks up finished ones
func (a *App) updateLoading() {
	if files := ebiten.DroppedFiles(); files != nil {
		name, loading, err := loadDropped(files)
		if err != nil {
			a.show(err.Error())
		} else {
			a.loading = loading
			a.message = "Loading " + displayName(name) + "..."
		}
	}

	select {
	case result := <-a.loading:
		a.loading = nil
		a.message = ""
		err := result.err
		if err == nil {
			err = a.play(result.song)
			go debug.FreeOSMemory()
		}
		if err != nil {
			a.show("Could not open it: " + err.Error())
		}
	default:
		// Still loading, or nothing to load
	}
}

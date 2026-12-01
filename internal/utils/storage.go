package utils

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var ErrFileTooLarge = errors.New("file is too large")

// ErrNoStoredFile means the bytes under a key are not on disk.
var ErrNoStoredFile = errors.New("stored file not found")

// keySize is the count of random bytes in a storage key. The key is their hex, so it has twice as many characters.
const keySize = 16

// tempPrefix starts the name of a file while it is written. A random key follows it, so the orphan sweep knows the
// name, and two writes of one key never share a temp file.
const tempPrefix = ".upload-"

// StoredFile is a file in the upload dir with a name in key form.
type StoredFile struct {
	Name    string
	Size    int64
	ModTime time.Time
}

// NewStorageKey returns a new random key for bytes in the upload dir.
func NewStorageKey() (string, error) {
	keyBytes := make([]byte, keySize)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", fmt.Errorf("failed to generate storage key: %w", err)
	}
	return hex.EncodeToString(keyBytes), nil
}

// AdoptFile moves the file at path, which must be inside dir, to a new random key in dir and returns the key and size.
// The move is a rename, so a large file takes no longer than a small one. A missing file gives ErrNoStoredFile.
func AdoptFile(dir, path string) (string, int64, error) {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return "", 0, fmt.Errorf("failed to find file in upload dir: %w", err)
	}
	key, err := NewStorageKey()
	if err != nil {
		return "", 0, err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	info, err := root.Stat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return "", 0, ErrNoStoredFile
	}
	if err != nil {
		return "", 0, fmt.Errorf("failed to read file: %w", err)
	}
	if err := root.Rename(rel, key); err != nil {
		return "", 0, fmt.Errorf("failed to store file: %w", err)
	}
	return key, info.Size(), nil
}

// CreateEmptyFile makes an empty file under a new random key in dir and returns the key.
func CreateEmptyFile(dir string) (string, error) {
	key, err := NewStorageKey()
	if err != nil {
		return "", err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	f, err := root.OpenFile(key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", fmt.Errorf("failed to create stored file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(key)
		return "", fmt.Errorf("failed to create stored file: %w", err)
	}
	return key, nil
}

// CopyStoredFile writes a copy of the bytes under srcKey to dstKey and returns its size. The copy is new bytes with a
// fresh modified time, never a link, so the orphan sweep sees it as new. A missing source gives ErrNoStoredFile.
// A copy already under dstKey is replaced, so a job that runs again, or two runs at once, can write it twice.
func CopyStoredFile(dir, srcKey, dstKey string) (int64, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return 0, fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	src, err := root.Open(srcKey)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, ErrNoStoredFile
	}
	if err != nil {
		return 0, fmt.Errorf("failed to open stored file: %w", err)
	}
	defer func() { _ = src.Close() }()

	info, err := src.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to read stored file: %w", err)
	}
	return writeStoredFile(root, dstKey, src, info.Size())
}

// OpenStoredFile opens the bytes under key for reading. A missing file gives ErrNoStoredFile.
// The file stays open after the dir closes, so the caller closes only the file.
func OpenStoredFile(dir, key string) (*os.File, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	f, err := root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoStoredFile
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open stored file: %w", err)
	}
	return f, nil
}

// SniffStoredFile returns the content type of the bytes under key, sniffed from their first 512 bytes.
func SniffStoredFile(dir, key string) (string, error) {
	f, err := OpenStoredFile(dir, key)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", fmt.Errorf("failed to read stored file: %w", err)
	}
	return sniffContentType(head[:n]), nil
}

// boxBrandTypes are the media types of the ISO BMFF brands that http.DetectContentType does not know. It calls them all
// application/octet-stream. The HEIC brands are the HEVC ones; a phone video names none of them.
var boxBrandTypes = map[string]string{
	"heic": "image/heic", "heix": "image/heic", "heim": "image/heic", "heis": "image/heic",
	"hevc": "image/heic", "hevx": "image/heic", "hevm": "image/heic", "hevs": "image/heic",
	"avif": "image/avif", "avis": "image/avif",
}

// sniffContentType is http.DetectContentType that also knows HEIC and AVIF. Both start with an ftyp box, whose major
// brand names the format, or is a generic one (mif1, msf1) with the format in the compatible brands after it.
func sniffContentType(head []byte) string {
	if len(head) >= 16 && string(head[4:8]) == "ftyp" {
		end := min(int(binary.BigEndian.Uint32(head)), len(head))
		// The major brand at byte 8, the minor version at 12, then the compatible brands.
		for i := 8; i+4 <= end; i += 4 {
			if i == 12 {
				continue
			}
			if mediaType, ok := boxBrandTypes[string(head[i:i+4])]; ok {
				return mediaType
			}
		}
	}
	return http.DetectContentType(head)
}

// inlineTypes are the sniffed types that the browser may show, not save. HTML and XML can run scripts on this origin,
// so they always save. The sniffer never gives an SVG type. HEIC is left out: Chromium cannot show it, so the viewer
// shows its preview.
var inlineTypes = map[string]bool{
	"application/pdf": true,
	"image/bmp":       true,
	"image/gif":       true,
	"image/avif":      true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"text/plain":      true,
	"video/mp4":       true,
	"video/webm":      true,
}

// ShowsInline says if the browser may show a file of the sniffed contentType.
func ShowsInline(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && inlineTypes[mediaType]
}

// writeStoredFile writes src under key through a temp file, so a file over maxBytes, or one that fails mid-write,
// is never kept under a real key. Each write has its own temp file, and the rename replaces key in one step.
func writeStoredFile(root *os.Root, key string, src io.Reader, maxBytes int64) (int64, error) {
	tmpKey, err := NewStorageKey()
	if err != nil {
		return 0, err
	}
	tmpName := tempPrefix + tmpKey
	tmp, err := root.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return 0, fmt.Errorf("failed to create stored file: %w", err)
	}
	defer func() { _ = root.Remove(tmpName) }()

	size, copyErr := io.Copy(tmp, io.LimitReader(src, maxBytes+1))
	if err := errors.Join(copyErr, tmp.Close()); err != nil {
		return 0, fmt.Errorf("failed to write stored file: %w", err)
	}
	if size > maxBytes {
		return 0, ErrFileTooLarge
	}

	if err := root.Rename(tmpName, key); err != nil {
		return 0, fmt.Errorf("failed to store file: %w", err)
	}
	return size, nil
}

// DiskSpace returns the size of the disk that holds dir and the bytes still free on it. Free counts only the space a
// normal user can take, so the blocks the disk keeps for root count as used.
func DiskSpace(dir string) (total, free int64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, 0, fmt.Errorf("failed to read disk space: %w", err)
	}
	blockSize := uint64(stat.Bsize)        //nolint:gosec // a block size is never negative
	total = int64(stat.Blocks * blockSize) //nolint:gosec // no disk holds 8 EiB
	free = int64(stat.Bavail * blockSize)  //nolint:gosec // no disk holds 8 EiB
	return total, free, nil
}

// sizeUnits are the units FormatSize steps through, 1024 apart, like the client's formatBytes.
var sizeUnits = []string{"KB", "MB", "GB", "TB"}

// FormatSize writes a byte count the way the client shows it, such as 512 B, 3.5 GB or 120 GB.
func FormatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	value := float64(size) / 1024
	unit := 0
	for value >= 1024 && unit < len(sizeUnits)-1 {
		value /= 1024
		unit++
	}
	if value < 10 {
		return fmt.Sprintf("%.1f %s", value, sizeUnits[unit])
	}
	return fmt.Sprintf("%.0f %s", value, sizeUnits[unit])
}

// RemoveStoredFile removes the bytes under key. A missing file counts as removed, so a job that runs again can call it twice.
func RemoveStoredFile(dir, key string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	if err := root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// ListStoredFiles calls fn with the files in dir last changed before cutoff, up to batchSize at a time.
// It skips all but regular files with a name in key form, so a wrong dir loses nothing.
func ListStoredFiles(dir string, cutoff time.Time, batchSize int, fn func([]StoredFile) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = root.Close() }()

	d, err := root.Open(".")
	if err != nil {
		return fmt.Errorf("failed to open upload dir: %w", err)
	}
	defer func() { _ = d.Close() }()

	for {
		entries, err := d.ReadDir(batchSize)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to read upload dir: %w", err)
		}

		var files []StoredFile
		for _, entry := range entries {
			if !entry.Type().IsRegular() || !isStorageName(entry.Name()) {
				continue
			}
			info, err := entry.Info()
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return fmt.Errorf("failed to read upload file: %w", err)
			}
			if info.ModTime().Before(cutoff) {
				files = append(files, StoredFile{Name: entry.Name(), Size: info.Size(), ModTime: info.ModTime()})
			}
		}
		if len(files) > 0 {
			if err := fn(files); err != nil {
				return err
			}
		}
	}
}

// isStorageName reports whether name is a storage key or the temp name of an upload.
func isStorageName(name string) bool {
	return IsStorageKey(strings.TrimPrefix(name, tempPrefix))
}

// IsStorageKey reports whether name has the form of a storage key: lowercase hex of keySize bytes.
func IsStorageKey(name string) bool {
	return len(name) == 2*keySize && strings.Trim(name, "0123456789abcdef") == ""
}

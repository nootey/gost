package file

import (
	"context"
	"encoding/json"
	"gost/internal/apperr"
	"gost/internal/utils"
	"io"
	"time"
)

type File struct {
	ID          int64     `json:"id"`
	ParentID    *int64    `json:"parent_id"`
	IsFolder    bool      `json:"is_folder"`
	Name        string    `json:"name"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// IsCopying is true until the copy job ends. Until then, nothing can go into the item, and it cannot be deleted or copied.
	IsCopying  bool `json:"is_copying"`
	IsFavorite bool `json:"is_favorite"`
	// IsHidden is true when the user hid the item. The list leaves it out unless it asks for hidden items.
	IsHidden bool `json:"is_hidden"`
}

// SortField is a column the list sorts by. The values match the list query.
type SortField string

const (
	SortByName SortField = "name"
	SortBySize SortField = "size"
	SortByType SortField = "type"
	SortByDate SortField = "date"
	// SortByModified sorts by updated_at: the time of the last rename, move or restore, or of the add if none.
	SortByModified SortField = "modified"
)

// foldersFirst splits a list into folders, then files, when the user's setting is on. This is the only place that
// applies that rule. Off, the list is one part, and Postgres sorts the rows the list indexes find.
// Postgres turns "(storage_key IS NULL) = false" into "storage_key IS NOT NULL", and the index does not match that. IS FALSE stays as it is.
var foldersFirst = map[bool][]string{true: {"(storage_key IS NULL) IS TRUE", "(storage_key IS NULL) IS FALSE"}}

// favoritesFirst splits the file list into the user's favorites, then the rest, when the user's setting is on. $1 is
// the user id. The favorites primary key (file_id, user_id) serves the check.
var favoritesFirst = map[bool][]string{true: {
	"EXISTS (SELECT 1 FROM favorites fav WHERE fav.file_id = files.id AND fav.user_id = $1)",
	"NOT EXISTS (SELECT 1 FROM favorites fav WHERE fav.file_id = files.id AND fav.user_id = $1)",
}}

// fileList lists one folder. The args are the user id, the folder id (0 for the root), the search, and whether to show
// hidden items. Select * must match fileFields. Split it by favoritesFirst and foldersFirst before a fetch.
var fileList = utils.KeysetList[SortField]{
	Select: "*",
	From:   "files",
	// trashed_at IS NULL must stay as it is, so the list indexes match. Hidden items are few, so the hidden check
	// filters rows the index found and needs no index of its own.
	Where: "user_id = $1 AND COALESCE(parent_id, 0) = $2::bigint AND trashed_at IS NULL AND strpos(lower(name), lower($3::text)) > 0" +
		" AND ($4::boolean OR hidden_at IS NULL)",
	// natural_sort reads each run of digits in a name as one number, so 2 comes before 10. The list indexes sort by
	// it, so every name key names it.
	Sorts: map[SortField][]string{
		SortByName:     {"lower(name) COLLATE natural_sort", "id"},
		SortBySize:     {"size_bytes", "lower(name) COLLATE natural_sort", "id"},
		SortByType:     {"content_type", "lower(name) COLLATE natural_sort", "id"},
		SortByDate:     {"created_at", "id"},
		SortByModified: {"updated_at", "id"},
	},
}

// trashList lists the items the user deleted, not the rows under them. An item marked for a permanent delete is gone
// for the user, so it is left out. The arg is the user id. Select * must match fileFields. Split it by foldersFirst
// before a fetch.
var trashList = utils.KeysetList[SortField]{
	Select: "*",
	From:   "files",
	// trash_root_id = id must stay as it is, so the trash index matches.
	Where: "user_id = $1 AND trash_root_id = id AND purge_requested_at IS NULL",
	Sorts: map[SortField][]string{
		SortByName: {"lower(name) COLLATE natural_sort", "id"},
		SortBySize: {"size_bytes", "lower(name) COLLATE natural_sort", "id"},
		SortByType: {"content_type", "lower(name) COLLATE natural_sort", "id"},
		SortByDate: {"trashed_at", "id"},
	},
}

// favoriteList lists the user's live favorites from all folders. The args are the user id and whether to show hidden
// items. Like the file list, the hidden check looks at the item only, not at the folders above it. Select f.* must
// match fileFields. Only files has a storage_key, so foldersFirst needs no table name. Split it by foldersFirst before
// a fetch. Every row is a favorite, so favoritesFirst has no use here.
var favoriteList = utils.KeysetList[SortField]{
	Select: "f.*",
	From:   "favorites fav JOIN files f ON f.id = fav.file_id",
	Where:  "fav.user_id = $1 AND f.user_id = $1 AND f.trashed_at IS NULL AND ($2::boolean OR f.hidden_at IS NULL)",
	Sorts: map[SortField][]string{
		SortByName: {"lower(f.name) COLLATE natural_sort", "f.id"},
		SortBySize: {"f.size_bytes", "lower(f.name) COLLATE natural_sort", "f.id"},
		SortByType: {"f.content_type", "lower(f.name) COLLATE natural_sort", "f.id"},
		SortByDate: {"f.created_at", "f.id"},
	},
}

// ListQuery picks one page of a folder. A ParentID of 0 means the root. An empty Search matches every name.
// ShowHidden adds the hidden items. FavoritesFirst and FoldersFirst are the user's sort settings.
type ListQuery struct {
	ParentID       int64
	Cursor         string
	PageSize       int
	Search         string
	Sort           SortField
	Desc           bool
	ShowHidden     bool
	FavoritesFirst bool
	FoldersFirst   bool
}

// TrashQuery picks one page of the trash. The date sort is the time of the delete. FoldersFirst is the user's setting.
type TrashQuery struct {
	Cursor       string
	PageSize     int
	Sort         SortField
	Desc         bool
	FoldersFirst bool
}

// FavoriteQuery picks one page of the favorites. The date sort is the time the item was added, not the time it
// became a favorite. ShowHidden adds the hidden items. FoldersFirst is the user's setting.
type FavoriteQuery struct {
	Cursor       string
	PageSize     int
	Sort         SortField
	Desc         bool
	ShowHidden   bool
	FoldersFirst bool
}

// Favorite is one of the user's favorites. Path names the folders from the root down to the item's folder. An item in
// the root has an empty Path.
type Favorite struct {
	File
	Path []string `json:"path"`
}

// RecentFile is one of the user's newest added or changed files. Path names the folders from the root down to the
// file's folder. A file in the root has an empty Path.
type RecentFile struct {
	File
	Path []string `json:"path"`
}

// RecentList is the user's newest added or changed files, newest first.
type RecentList struct {
	Files []*RecentFile `json:"files"`
}

// LargestFile is one of the user's largest files. Path names the folders from the root down to the file's folder. A
// file in the root has an empty Path.
type LargestFile struct {
	File
	Path []string `json:"path"`
}

// Dashboard is the user's storage at a glance: the disk the files live on, the live items, the trash, the live files
// by kind, and the largest files. Kinds and files come largest first.
type Dashboard struct {
	Disk Disk `json:"disk"`
	// StorageLimitBytes caps the user's files and trash together. Nil means no limit, so only the disk caps them.
	StorageLimitBytes *int64         `json:"storage_limit_bytes"`
	Files             ItemTotals     `json:"files"`
	Trash             ItemTotals     `json:"trash"`
	Kinds             []*KindTotal   `json:"kinds"`
	Largest           []*LargestFile `json:"largest"`
}

// Disk is the size of the disk that holds the upload dir and the bytes still free on it. Other data on the disk, such
// as thumbnails, previews and other users' files, takes space too.
type Disk struct {
	TotalBytes int64 `json:"total_bytes"`
	FreeBytes  int64 `json:"free_bytes"`
}

// ItemTotals counts folders and files and adds up the file sizes.
type ItemTotals struct {
	Folders   int64 `json:"folders"`
	Files     int64 `json:"files"`
	SizeBytes int64 `json:"size_bytes"`
}

// KindTotal counts the user's live files of one kind and adds up their sizes.
type KindTotal struct {
	Kind      utils.FileKind `json:"kind"`
	Files     int64          `json:"files"`
	SizeBytes int64          `json:"size_bytes"`
}

// TrashedFile is an item the user deleted. ParentID is the folder it was in.
type TrashedFile struct {
	File
	TrashedAt time.Time `json:"trashed_at"`
}

type UploadResponse struct {
	apperr.SuccessResponse
	File *File `json:"file"`
}

type PathEntry struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// FolderPath lists a folder and its parents, root first. The root itself is not in it.
type FolderPath struct {
	Path []*PathEntry `json:"path"`
}

type CreateFileRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type FileResponse struct {
	apperr.SuccessResponse
	File *File `json:"file"`
}

type CreateFolderRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type FolderResponse struct {
	apperr.SuccessResponse
	Folder *File `json:"folder"`
}

// CreateFolderTreeRequest names the folders of a folder upload by their paths, such as "Photos/2024".
type CreateFolderTreeRequest struct {
	ParentID *int64   `json:"parent_id"`
	Paths    []string `json:"paths"`
}

// FolderTreeResponse gives the ID of each folder of a folder upload by its path.
type FolderTreeResponse struct {
	apperr.SuccessResponse
	Folders map[string]int64 `json:"folders"`
}

type RenameRequest struct {
	Name string `json:"name"`
}

type RenameResponse struct {
	apperr.SuccessResponse
	File *File `json:"file"`
}

type ItemsRequest struct {
	IDs []int64 `json:"ids"`
}

// FileContent is one file's bytes, open for a download. The caller closes Content.
// ETag is the storage key: the bytes under a key never change, because a copy writes new keys.
type FileContent struct {
	Name        string
	ContentType string
	ModTime     time.Time
	ETag        string
	Content     io.ReadSeekCloser
}

// DownloadState is where a zip download is: building, ready or failed.
type DownloadState string

const (
	DownloadBuilding DownloadState = "building"
	DownloadReady    DownloadState = "ready"
	DownloadFailed   DownloadState = "failed"
)

// Download is a zip of a folder or many items. Error says why a failed zip failed. SizeBytes is the bytes of the files
// in it while it builds, and the size of the zip once ready. ExpiresAt is when the sweep removes it. Downloaded is
// true once the user got the ready zip.
type Download struct {
	ID         int64         `json:"id"`
	Name       string        `json:"name"`
	State      DownloadState `json:"state"`
	Error      string        `json:"error,omitempty"`
	SizeBytes  int64         `json:"size_bytes"`
	CreatedAt  time.Time     `json:"created_at"`
	ExpiresAt  time.Time     `json:"expires_at"`
	Downloaded bool          `json:"downloaded"`
}

// ZipStreamReason says why a zip streams straight to the browser instead of being built.
type ZipStreamReason string

const (
	ZipOverCap ZipStreamReason = "over_cap"
	ZipNoRoom  ZipStreamReason = "no_room"
)

// ZipRequest is what a zip request led to: a download that a job builds, or, with no Download, a zip that streams for
// the reason in Stream.
type ZipRequest struct {
	Name     string
	Download *Download
	Stream   ZipStreamReason
}

// ZipStream is a zip that goes straight to the browser. Write sends it, and stops when ctx ends.
type ZipStream struct {
	Name  string
	Write func(ctx context.Context, w io.Writer) error
}

// zipFolder is a folder the zip job still has to read, with its path in the zip.
type zipFolder struct {
	id   int64
	path string
}

// scaledCopy is a kind of smaller copy that the server makes of a picture, on the first request, and keeps under the
// picture's storage key.
type scaledCopy struct {
	dir   string
	edge  int
	types map[string]bool
	name  string
	tag   string
	none  error
}

// DownloadResponse holds the download a job builds, or Stream true when the zip streams instead: the client then loads
// the stream route with the same ids.
type DownloadResponse struct {
	apperr.SuccessResponse
	Download *Download `json:"download,omitempty"`
	Stream   bool      `json:"stream,omitempty"`
}

// DownloadList is the user's newest downloads, newest first. MaxZipBytes is the largest zip the server builds.
type DownloadList struct {
	Downloads   []*Download `json:"downloads"`
	MaxZipBytes int64       `json:"max_zip_bytes"`
}

// PasteRequest moves or copies the items into one folder. A missing or null ParentID means the root.
type PasteRequest struct {
	IDs      []int64 `json:"ids"`
	ParentID *int64  `json:"parent_id"`
}

// ActivityEvent is one kind of event in an item's audit log.
type ActivityEvent string

const (
	EventUploaded ActivityEvent = "uploaded"
	EventCreated  ActivityEvent = "created"
	EventCopied   ActivityEvent = "copied"
	EventRenamed  ActivityEvent = "renamed"
	EventMoved    ActivityEvent = "moved"
	EventTrashed  ActivityEvent = "trashed"
	EventRestored ActivityEvent = "restored"
	EventPurged   ActivityEvent = "purged"
	// EventExpired is a purge the trash sweep asked for after the retention days.
	EventExpired  ActivityEvent = "expired"
	EventHidden   ActivityEvent = "hidden"
	EventUnhidden ActivityEvent = "unhidden"
)

// hiddenEvents is the audit event of a hide (true) or an unhide (false).
var hiddenEvents = map[bool]ActivityEvent{true: EventHidden, false: EventUnhidden}

// activityList lists one record's audit log, newest first. The args are the user id and the item id.
var activityList = utils.KeysetList[SortField]{
	Select: "id, event, metadata, created_at",
	From:   "activity_logs",
	Where:  "user_id = $1 AND category = 'file' AND record_id = $2::bigint",
	Sorts:  map[SortField][]string{SortByDate: {"id"}},
}

// userActivityList lists the audit log of all the user's items, newest first. The arg is the user id.
var userActivityList = utils.KeysetList[SortField]{
	Select: "id, event, metadata, created_at",
	From:   "activity_logs",
	Where:  "user_id = $1 AND category = 'file'",
	Sorts:  map[SortField][]string{SortByDate: {"id"}},
}

// Activity is one event in an item's audit log. Metadata holds the item's name and its folder's name at the time
// (a null folder is Home), and the values of the event: "old_name" for a rename, "from" for a move.
type Activity struct {
	ID        int64           `json:"id"`
	Event     ActivityEvent   `json:"event"`
	Metadata  json.RawMessage `json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
}

// ActivityQuery picks one page of an audit log, newest first.
type ActivityQuery struct {
	Cursor   string
	PageSize int
}

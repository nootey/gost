package utils

import "strings"

// FileKind is a group of file types, such as pictures. The values are part of the API.
type FileKind string

const (
	KindPictures  FileKind = "pictures"
	KindVideos    FileKind = "videos"
	KindAudio     FileKind = "audio"
	KindDocuments FileKind = "documents"
	KindArchives  FileKind = "archives"
	KindOther     FileKind = "other"
)

// kindByExtension goes before the sniffed type. The sniffer knows few types: it calls a phone video in a .mov or a
// .heic picture application/octet-stream, and a .docx application/zip. .ts is left out: it is a video and a script.
var kindByExtension = map[string]FileKind{
	"jpg": KindPictures, "jpeg": KindPictures, "png": KindPictures, "gif": KindPictures, "webp": KindPictures,
	"bmp": KindPictures, "heic": KindPictures, "heif": KindPictures, "avif": KindPictures, "tif": KindPictures,
	"tiff": KindPictures, "svg": KindPictures, "ico": KindPictures, "psd": KindPictures, "raw": KindPictures,
	"dng": KindPictures, "cr2": KindPictures, "cr3": KindPictures, "nef": KindPictures, "arw": KindPictures,
	"orf": KindPictures, "rw2": KindPictures,

	"mp4": KindVideos, "m4v": KindVideos, "mov": KindVideos, "mkv": KindVideos, "webm": KindVideos,
	"avi": KindVideos, "wmv": KindVideos, "flv": KindVideos, "mpg": KindVideos, "mpeg": KindVideos,
	"3gp": KindVideos, "mts": KindVideos, "m2ts": KindVideos, "vob": KindVideos, "ogv": KindVideos,

	"mp3": KindAudio, "m4a": KindAudio, "aac": KindAudio, "flac": KindAudio, "wav": KindAudio,
	"ogg": KindAudio, "oga": KindAudio, "opus": KindAudio, "wma": KindAudio, "aif": KindAudio,
	"aiff": KindAudio, "mid": KindAudio, "midi": KindAudio, "amr": KindAudio,

	"pdf": KindDocuments, "txt": KindDocuments, "md": KindDocuments, "rtf": KindDocuments,
	"doc": KindDocuments, "docx": KindDocuments, "odt": KindDocuments, "xls": KindDocuments,
	"xlsx": KindDocuments, "ods": KindDocuments, "csv": KindDocuments, "ppt": KindDocuments,
	"pptx": KindDocuments, "odp": KindDocuments, "epub": KindDocuments, "mobi": KindDocuments,
	"pages": KindDocuments, "numbers": KindDocuments, "key": KindDocuments, "tex": KindDocuments,

	"zip": KindArchives, "rar": KindArchives, "7z": KindArchives, "tar": KindArchives, "gz": KindArchives,
	"tgz": KindArchives, "bz2": KindArchives, "xz": KindArchives, "zst": KindArchives, "iso": KindArchives,
	"dmg": KindArchives,
}

// kindBySniffedType is for a sniffed type that its group does not name.
var kindBySniffedType = map[string]FileKind{
	"application/pdf":              KindDocuments,
	"application/zip":              KindArchives,
	"application/x-gzip":           KindArchives,
	"application/x-rar-compressed": KindArchives,
	"application/ogg":              KindAudio,
}

var kindByTypeGroup = map[string]FileKind{
	"image": KindPictures,
	"video": KindVideos,
	"audio": KindAudio,
	"text":  KindDocuments,
}

// KindOf says which kind a file is, from its lowercase extension without the dot and its sniffed media type.
func KindOf(extension, mediaType string) FileKind {
	if kind, ok := kindByExtension[extension]; ok {
		return kind
	}
	if kind, ok := kindBySniffedType[mediaType]; ok {
		return kind
	}
	group, _, _ := strings.Cut(mediaType, "/")
	if kind, ok := kindByTypeGroup[group]; ok {
		return kind
	}
	return KindOther
}

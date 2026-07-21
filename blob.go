package imagor

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/cshum/imagor/fanoutreader"
)

type BlobType int

const maxMemorySize = int64(100 << 20)

const (
	BlobTypeUnknown BlobType = iota
	BlobTypeEmpty
	BlobTypeMemory
	BlobTypeJSON
	BlobTypeJPEG
	BlobTypePNG
	BlobTypeGIF
	BlobTypeWEBP
	BlobTypeJXL
	BlobTypeAVIF
	BlobTypeHEIF
	BlobTypeTIFF
	BlobTypeJP2
	BlobTypeBMP
	BlobTypePDF
	BlobTypeSVG
	BlobTypeRAF
	BlobTypeORF
	BlobTypeRW2
	BlobTypeX3F
	BlobTypeCR3
	BlobTypeCR2
)

type Blob struct {
	newReader      func() (r io.ReadCloser, size int64, err error)
	newReadSeeker  func() (rs io.ReadSeekCloser, size int64, err error)
	fanout         bool
	fanoutInstance *fanoutreader.Fanout
	readerMu       sync.Mutex
	initReader     io.ReadCloser
	once           sync.Once
	sniffBuf       []byte
	err            error
	size           int64
	blobType       BlobType
	filepath       string
	contentType    string
	memory         *memory

	Header http.Header
	Stat   *Stat
}

type Stat struct {
	ModifiedTime time.Time
	ETag         string
	Size         int64
}

func NewBlob(newReader func() (reader io.ReadCloser, size int64, err error)) *Blob {
	_ = "STUB: not implemented"
	return nil
}

func NewBlobFromFile(filepath string, checks ...func(os.FileInfo) error) *Blob {
	_ = "STUB: not implemented"
	return nil
}

func NewBlobFromJsonMarshal(v any) *Blob { _ = "STUB: not implemented"; return nil }

func NewBlobFromBytes(buf []byte) *Blob { _ = "STUB: not implemented"; return nil }

func NewBlobFromMemory(buf []byte, width, height, bands int) *Blob {
	_ = "STUB: not implemented"
	return nil
}

func NewEmptyBlob() *Blob { _ = "STUB: not implemented"; return nil }

var jpegHeader = []byte("\xFF\xD8\xFF")
var gifHeader = []byte("\x47\x49\x46")
var webpHeader = []byte("\x57\x45\x42\x50")
var pngHeader = []byte("\x89\x50\x4E\x47")
var bmpHeader = []byte("BM")
var pdfHeader = []byte("\x25\x50\x44\x46")

var ftyp = []byte("ftyp")
var heic = []byte("heic")
var mif1 = []byte("mif1")
var msf1 = []byte("msf1")
var avif = []byte("avif")

var jp2 = []byte{0x6a, 0x70, 0x32, 0x20}

var jpx = []byte{0x6a, 0x70, 0x78, 0x20}

var jpm = []byte{0x6a, 0x70, 0x6D, 0x20}

var tifII = []byte("\x49\x49\x2A\x00")
var tifMM = []byte("\x4D\x4D\x00\x2A")

var rafHeader = []byte("FUJIFILMCCD-RAW")
var orfHeaderII = []byte("\x49\x49\x52\x4F")
var orfHeaderMM = []byte("\x4D\x4D\x4F\x52")
var rw2Header = []byte("\x49\x49\x55\x00")
var x3fHeader = []byte("\x46\x4F\x56\x62")
var cr3Brand = []byte("crx ")
var cr2Magic = []byte("\x43\x52")

var jxlHeader = []byte("\xff\x0a")
var jxlHeaderISOBMFF = []byte("\x00\x00\x00\x0C\x4A\x58\x4C\x20\x0D\x0A\x87\x0A")

const (
	jxlHeaderLen        = 2
	jxlHeaderISOBMFFLen = 12
)

var jsonPrefix = []byte(`{"`)
var (
	svgComment       = regexp.MustCompile(`(?s)<!--.*?-->`)
	svgTagRegex      = regexp.MustCompile(`(?si)\A\s*(?:(<!DOCTYPE\s+svg([\s:]+.*?>|>))\s*)*<svg\b`)
	svgTagInXMLRegex = regexp.MustCompile(`(?si)\A<\?xml\b.*?\?>\s*(?:(<!DOCTYPE\s+svg([\s:]+.*?>|>))\s*)*<svg\b`)
)

type readSeekNopCloser struct {
	io.ReadSeeker
}

func (readSeekNopCloser) Close() error { _ = "STUB: not implemented"; return nil }

type hybridReadSeeker struct {
	reader        io.ReadCloser
	seeker        io.ReadSeekCloser
	newReadSeeker func() (io.ReadSeekCloser, int64, error)
}

func (h *hybridReadSeeker) Read(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (h *hybridReadSeeker) Seek(offset int64, whence int) (_ int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (h *hybridReadSeeker) Close() (err error) { _ = "STUB: not implemented"; return nil }

type memory struct {
	data   []byte
	width  int
	height int
	bands  int
}

func newEmptyReader() (io.ReadCloser, int64, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), 0, nil
}

type prefixedReadCloser struct {
	prefix *bytes.Reader
	reader io.ReadCloser
}

func (r *prefixedReadCloser) Read(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (r *prefixedReadCloser) Close() error { _ = "STUB: not implemented"; return nil }

func (b *Blob) init() {
	b.once.Do(b.doInit)
}

func (b *Blob) installFanoutLocked(reader io.ReadCloser, size int64) {
	_ = "STUB: not implemented"
	return
}

func (b *Blob) promoteInitReaderToFanoutLocked() bool { _ = "STUB: not implemented"; return false }

func (b *Blob) setFanout(enabled bool) { _ = "STUB: not implemented"; return }

func (b *Blob) doInit() { _ = "STUB: not implemented"; return }

func (b *Blob) IsEmpty() bool { _ = "STUB: not implemented"; return false }

func (b *Blob) SupportsAnimation() bool { _ = "STUB: not implemented"; return false }

func (b *Blob) IsRaw() bool { _ = "STUB: not implemented"; return false }

func (b *Blob) BlobType() BlobType { _ = "STUB: not implemented"; return *new(BlobType) }

func (b *Blob) Sniff() []byte { _ = "STUB: not implemented"; return nil }

func (b *Blob) Size() int64 { _ = "STUB: not implemented"; return 0 }

func (b *Blob) FilePath() string { _ = "STUB: not implemented"; return "" }

func (b *Blob) Memory() (data []byte, width, height, bands int, ok bool) {
	_ = "STUB: not implemented"
	return nil, 0, 0, 0, false
}

func (b *Blob) SetContentType(contentType string) { _ = "STUB: not implemented"; return }

func (b *Blob) ContentType() string { _ = "STUB: not implemented"; return "" }

func (b *Blob) NewReader() (reader io.ReadCloser, size int64, err error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), 0, nil
}

func (b *Blob) NewReadSeeker() (io.ReadSeekCloser, int64, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadSeekCloser), 0, nil
}

func (b *Blob) ReadAll() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b *Blob) Err() error { _ = "STUB: not implemented"; return nil }

func (b *Blob) Release() error { _ = "STUB: not implemented"; return nil }

func isBlobEmpty(blob *Blob) bool { _ = "STUB: not implemented"; return false }

func checkBlob(blob *Blob, err error) (*Blob, error) { _ = "STUB: not implemented"; return nil, nil }

func getExtension(typ BlobType) (ext string) { _ = "STUB: not implemented"; return "" }

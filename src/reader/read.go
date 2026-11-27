package reader

var KnownFileHeaders = map[string][]byte{
	"gzip": {0x1F, 0x8B},
}

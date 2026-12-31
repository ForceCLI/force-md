package internal

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

var ConvertNumericXMLEntities = true

const declaration = `<?xml version="1.0" encoding="UTF-8"?>`

var emptyRoot = regexp.MustCompile(`^<\w+[^<>]*/>$`)

func DisableIndent(e *xml.Encoder) {
	e.Indent("", "")
}

func EnableIndent(e *xml.Encoder) {
	e.Indent("", "    ")
}

// EmptyElementKeeper is implemented by metadata types that Salesforce writes
// with empty elements as <name></name> instead of <name/>.  Marshal leaves
// their empty elements open, except for those with attributes, such as
// <name xsi:nil="true"/>, which Salesforce still writes self-closed.
type EmptyElementKeeper interface {
	KeepEmptyElements()
}

// SelfClosedElementNamer is implemented by an EmptyElementKeeper whose
// complex elements Salesforce writes self-closed when they have no children,
// such as a flow's <value/>, while it writes its empty text elements open.
type SelfClosedElementNamer interface {
	SelfClosedElements() []string
}

func Marshal(t interface{}) ([]byte, error) {
	var b bytes.Buffer
	w := &b

	fmt.Fprintln(w, declaration)
	m, err := xml.MarshalIndent(t, "", "    ")
	if err != nil {
		return nil, errors.Wrap(err, "serializing metadata")
	}
	if _, ok := t.(EmptyElementKeeper); ok {
		m = SelfClosingWithAttributes(m)
		if n, ok := t.(SelfClosedElementNamer); ok {
			m = SelfClosingNamed(m, n.SelfClosedElements())
		}
	} else {
		m = SelfClosing(m)
	}
	m = literalWhitespace(m)
	if ConvertNumericXMLEntities {
		m = htmlEntities(m)
	}
	if _, err = w.Write(m); err != nil {
		return nil, errors.Wrap(err, "writing xml")
	}
	fmt.Fprintln(w, "")
	// Salesforce follows an empty, self-closed root element with a blank line
	if emptyRoot.Match(m) {
		fmt.Fprintln(w, "")
	}
	return b.Bytes(), nil
}

// WriteToFile serializes t and writes it to fileName, or to stdout if fileName
// is "-".  It does not close stdout.  See replaceFile for how it writes
// fileName.
func WriteToFile(t interface{}, fileName string) error {
	b, err := Marshal(t)
	if err != nil {
		return errors.Wrap(err, "marshalling")
	}
	if fileName == "-" {
		if _, err = os.Stdout.Write(b); err != nil {
			return errors.Wrap(err, "writing xml")
		}
		return nil
	}
	return replaceFile(fileName, b)
}

// replaceFile writes b to a temporary file in fileName's directory and renames
// it to fileName, so that fileName holds either its previous contents or all
// of b, and never a partial write.  If fileName is a symlink, replaceFile
// replaces the file it points to.  The new file keeps the permission bits of
// the file it replaces; a file that did not exist gets 0666 less the umask, as
// os.Create would give it.  replaceFile removes the temporary file if any step
// fails.
func replaceFile(fileName string, b []byte) (err error) {
	if target, err := filepath.EvalSymlinks(fileName); err == nil {
		fileName = target
	}
	perm := os.FileMode(0666)
	info, statErr := os.Stat(fileName)
	if statErr == nil {
		perm = info.Mode().Perm()
	}
	f, err := createTemp(filepath.Dir(fileName), filepath.Base(fileName), perm)
	if err != nil {
		return errors.Wrap(err, "creating temporary file")
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	if statErr == nil {
		// The umask applied by createTemp can clear bits that the existing
		// file has.
		if err = f.Chmod(perm); err != nil {
			return errors.Wrap(err, "setting file mode")
		}
	}
	if _, err = f.Write(b); err != nil {
		return errors.Wrap(err, "writing xml")
	}
	if err = f.Close(); err != nil {
		return errors.Wrap(err, "closing file")
	}
	if err = os.Rename(f.Name(), fileName); err != nil {
		return errors.Wrap(err, "replacing file")
	}
	return nil
}

// createTemp creates a new file named .<base>.<random number>.tmp in dir with
// permission bits perm less the umask.  The name does not end in the
// metadata file's suffix, so commands that scan dir for metadata skip it.
func createTemp(dir, base string, perm os.FileMode) (*os.File, error) {
	for range 100 {
		name := filepath.Join(dir, "."+base+"."+strconv.FormatUint(uint64(rand.Uint32()), 10)+".tmp")
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if os.IsExist(err) {
			continue
		}
		return f, err
	}
	return nil, errors.Errorf("no unused temporary file name for %s in %s", base, dir)
}

func htmlEntities(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("&#39;"), []byte("&apos;"))
	b = bytes.ReplaceAll(b, []byte("&#34;"), []byte("&quot;"))
	return b
}

// encoding/xml escapes newlines and tabs in character data as &#xA; and
// &#x9;.  Salesforce writes them as literal characters.
func literalWhitespace(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("&#xA;"), []byte("\n"))
	b = bytes.ReplaceAll(b, []byte("&#x9;"), []byte("\t"))
	return b
}

// Make empty tags self-closing
func SelfClosing(b []byte) []byte {
	emptyTag := regexp.MustCompile(`<(\w+)(\s*[^>]*)>\s*</[^>]+>`)
	return emptyTag.ReplaceAll(b, []byte(`<$1$2/>`))
}

// Make empty tags with the given names self-closing
func SelfClosingNamed(b []byte, names []string) []byte {
	if len(names) == 0 {
		return b
	}
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = regexp.QuoteMeta(n)
	}
	emptyTag := regexp.MustCompile(`<(` + strings.Join(quoted, "|") + `)>\s*</[^>]+>`)
	return emptyTag.ReplaceAll(b, []byte(`<$1/>`))
}

// Make empty tags that have attributes self-closing
func SelfClosingWithAttributes(b []byte) []byte {
	emptyTag := regexp.MustCompile(`<(\w+)(\s+[^>]*[^/>])>\s*</[^>]+>`)
	return emptyTag.ReplaceAll(b, []byte(`<$1$2/>`))
}

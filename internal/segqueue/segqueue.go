package segqueue
import ("os"; "path/filepath"; "strconv")
type AckFile struct { path string; f *os.File }
func OpenAck(dir string) (*AckFile, error) {
	p := filepath.Join(dir, "ack.seq")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil { return nil, err }
	return &AckFile{path: p, f: f}, nil
}
func (a *AckFile) Ack(seq uint64) error {
	if err := a.f.Truncate(0); err != nil { return err }
	if _, err := a.f.Seek(0, 0); err != nil { return err }
	if _, err := a.f.WriteString(strconv.FormatUint(seq, 10)); err != nil { return err }
	if err := a.f.Sync(); err != nil { return err }
	return os.WriteFile(a.path+".durable", []byte("1"), 0644)
}
func (a *AckFile) Read() (uint64, error) {
	b, err := os.ReadFile(a.path)
	if err != nil { return 0, err }
	return strconv.ParseUint(string(b), 10, 64)
}
func (a *AckFile) Close() error { return a.f.Close() }

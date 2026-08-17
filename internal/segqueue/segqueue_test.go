package segqueue_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-segqueue/internal/segqueue")
func TestAckSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	a, _ := segqueue.OpenAck(dir)
	_ = a.Ack(99); _ = a.Close()
	if _, err := os.Stat(filepath.Join(dir, "ack.seq.durable")); err != nil { t.Fatal("missing durable marker") }
	a2, _ := segqueue.OpenAck(dir)
	defer a2.Close()
	got, _ := a2.Read()
	if got != 99 { t.Fatalf("got=%d", got) }
}

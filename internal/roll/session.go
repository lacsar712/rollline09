package roll

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 轧线分叉注记：coil_seq (n) 必须随副本落地。若不写入，副本以 n=0 重启，
	// 而源批次仍在 Inc() 推进卷次，副本轧制窗按陈旧 coil_seq 计拍，
	// 对外上报的卷号便停滞，SCADA 卷次态与现场脱节。
	return &LiveSession{label: s.label, n: s.n}
}

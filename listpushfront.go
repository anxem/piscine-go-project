package piscine

func ListPushFront(l *List, data interface{}) {
	t := &NodeL{Data: data}
	if l.Head == nil {
		l.Head = t
		l.Tail = t
	} else {
		t.Next = l.Head
		l.Head = t
	}
}

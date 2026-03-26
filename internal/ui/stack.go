package ui

type navStack struct {
	views []View
}

func (s *navStack) push(v View) {
	s.views = append(s.views, v)
}

func (s *navStack) pop() View {
	if len(s.views) == 0 {
		return nil
	}
	v := s.views[len(s.views)-1]
	s.views = s.views[:len(s.views)-1]
	return v
}

func (s *navStack) peek() View {
	if len(s.views) == 0 {
		return nil
	}
	return s.views[len(s.views)-1]
}

func (s *navStack) depth() int {
	return len(s.views)
}

func (s *navStack) clear() {
	s.views = nil
}

func (s *navStack) titles() []string {
	titles := make([]string, len(s.views))
	for i, v := range s.views {
		titles[i] = v.Title()
	}
	return titles
}

// replaceTop replaces the topmost view.
func (s *navStack) replaceTop(v View) {
	if len(s.views) > 0 {
		s.views[len(s.views)-1] = v
	}
}

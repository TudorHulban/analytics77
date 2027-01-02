package metrics

func (m *MetaActive[T]) NumberValues() int64 {
	if m == nil {
		return 0
	}

	mask := m.occupied.Load() & 0b0111_1111
	if mask == 0 {
		return 0
	}

	var result int64

	for ix := range 7 {
		if mask&(1<<ix) == 0 {
			continue
		}

		if m.Names[ix].Load() == nil {
			continue
		}

		result += int64(m.Values[ix].Load())
	}

	return result
}

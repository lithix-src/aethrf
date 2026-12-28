package mpegts

// section puts a table together that comes in several packets.
type section struct {
	data []byte
	on   bool // The start was there, and nothing is missing since.
	last byte
}

func (s *section) push(count byte, starts bool, b []byte, done func([]byte)) {
	if count == s.last && s.on && !starts {
		return // Sent twice.
	}
	if s.on && count != (s.last+1)&15 {
		s.on = false
	}
	s.last = count
	if starts {
		skip := int(b[0]) + 1
		if skip > len(b) {
			s.on = false
			return
		}
		if s.on {
			s.data = append(s.data, b[1:skip]...)
			s.whole(done)
		}
		s.data, s.on, b = s.data[:0], true, b[skip:]
	}
	if s.on {
		s.data = append(s.data, b...)
		s.whole(done)
	}
}

// whole gives out what is complete.
func (s *section) whole(done func([]byte)) {
	for len(s.data) >= 3 && s.data[0] != 0xff {
		n := 3 + int(s.data[1]&15)<<8 + int(s.data[2])
		if n > maxSection {
			s.on = false
			return
		}
		if len(s.data) < n {
			return
		}
		if one := s.data[:n]; n >= 12 && checksum(one) == 0 {
			done(one)
		}
		s.data = s.data[n:]
	}
	if len(s.data) > 0 && s.data[0] == 0xff {
		s.on = false // Only filling until the next one starts.
	}
}

// checksum is zero for a table that ends with its own.
func checksum(b []byte) uint32 {
	sum := uint32(0xffffffff)
	for _, v := range b {
		sum ^= uint32(v) << 24
		for range 8 {
			if sum&(1<<31) != 0 {
				sum = sum<<1 ^ 0x04c11db7
			} else {
				sum <<= 1
			}
		}
	}
	return sum
}

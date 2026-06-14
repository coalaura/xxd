package xxd

type Options struct {
	VarName       string
	Len           int64
	RevertSeek    int64
	Seek          int64
	DisplayOffset int64
	Cols          int
	GroupSize     int
	Autoskip      bool
	Bits          bool
	EBCDIC        bool
	Include       bool
	Plain         bool
	Revert        bool
	SeekRel       bool
	SeekEnd       bool
	Upper         bool
}

func (o *Options) resolveDefaults() {
	if o.Bits {
		o.Plain = false
	}

	if o.Bits {
		if o.Cols == -1 {
			o.Cols = 6
		}

		if o.GroupSize == -1 {
			o.GroupSize = 1
		}
	} else if o.Include {
		if o.Cols == -1 {
			o.Cols = 12
		}

		o.GroupSize = 0
	} else if o.Plain {
		if o.Cols == -1 {
			o.Cols = 30
		}

		o.GroupSize = 0
	} else {
		if o.Cols == -1 {
			o.Cols = 16
		}

		if o.GroupSize == -1 {
			o.GroupSize = 2
		}
	}

	if o.GroupSize == -1 {
		o.GroupSize = 0
	}

	if o.Plain {
		if o.Cols < 0 {
			o.Cols = 30
		}

		return
	}

	if o.Cols <= 0 {
		o.Cols = 16
	} else if o.Cols > 256 {
		o.Cols = 256
	}
}

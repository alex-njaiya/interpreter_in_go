package lexer

type Lexer struct {
	input        string
	position     int  // current positon in input(points to current char)
	readPosition int  // current reading position in input (after current character)
	currentChar  byte // current character under examination
}

func New(input string) *Lexer {
	l := &lexer{input: input}
	l.readChar()
	return l
}

// read the character and advance the position in the input string
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) { // check whether we have reached the end of our input
		l.ch = 0
	} else { // if we haven't reached the end of our input set the current char under examination to the next character
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition += 1
}

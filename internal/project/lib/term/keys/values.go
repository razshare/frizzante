package keys

var Backspace = byte(127)
var CtrlBackspace = byte(8)
var CtrlC = byte(3)
var Enter = byte(13)
var Spacebar = byte(32)
var Escape = byte(27)
var CtrlL = byte(12)
var ArrowUp = []byte{27, 91, 65}
var ArrowDown = []byte{27, 91, 66}
var ArrowLeft = []byte{27, 91, 68}
var CtrlArrowLeft = []byte{27, 91, 49, 59, 53, 68}
var ArrowRight = []byte{27, 91, 67}
var CtrlArrowRight = []byte{27, 91, 49, 59, 53, 67}
var MouseScrollDown = []byte{27, 79, 66, 27, 79, 66, 27, 79, 66}
var MouseScrollUp = []byte{27, 79, 65, 27, 79, 65, 27, 79, 65}
var F1 = []byte{27, 79, 80}

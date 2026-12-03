package console

//const SavePosition = "\033[s"
//const RestorePosition = "\033[u"

const SavePosition = "\0337"
const RestorePosition = "\0338"
const MoveToStart = "\033[H"
const Hide = "\033[?25l"
const Show = "\033[?25h"
const CarriageReturn = '\r'
const LineFeed = '\n'
const UseAlternate = "\x1b[?1049h"
const UseOriginal = "\x1b[?1049l"
const ClearAll = "\033[2Js"
const ClearLine = "\033[2K"
const ClearUntilEnd = "\033[0J"
const Ctrl = "\x1b[1;5"
const Shift = "\x1b[1;2"
const MouseReportEnable = "\033[?1000h\033[?1006h"
const MouseReportDisable = "\033[?1000l\033[?1006l"

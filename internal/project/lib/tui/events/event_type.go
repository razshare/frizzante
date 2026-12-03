package events

type EventType int

const EventTypeStart EventType = 0
const EventTypeError EventType = 1
const EventTypeText EventType = 2
const EventTypeModifierCtrl EventType = 3
const EventTypeModifierShift EventType = 4
const EventTypeTick EventType = 5
const EventMouseClick EventType = 6
const EventMouseScrollUp EventType = 7
const EventMouseScrollDown EventType = 8

package console

type AppEventType int

const AppEventTypeStart AppEventType = 0
const AppEventTypeError AppEventType = 1
const AppEventTypeData AppEventType = 2
const AppEventTypeTick AppEventType = 3

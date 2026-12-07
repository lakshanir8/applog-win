package applog

// Windows Event Log counterpart of the Mac OSLogSink (os.Logger).
//
// On the Mac every record goes to os.Logger under the subsystem and the record's category, at debug, info, notice or
// error, with the message marked public. Here every record goes to the Application event log under the source
// EventSource, as one string `<category> <message>`, with the level mapped onto an event type:
//
//	Mac level  Event Log type
//	debug      not written (os.Logger keeps debug in memory only; the file sink drops it too, and a presence
//	           sample every half minute would flood the log)
//	info       Information
//	notice     Warning   (os.Logger persists notice by default: a retry or a slow success is worth a look)
//	error      Error
//
// The string is built only from a Record, so no title, note or path can reach the Event Log.

// EventSource is the Event Log source name, the counterpart of AppLog.subsystem.
const EventSource = "CadenceWin"

// Windows event types (EVENTLOG_*_TYPE).
const (
	EventError       uint16 = 0x0001
	EventWarning     uint16 = 0x0002
	EventInformation uint16 = 0x0004
)

// EventIDBase plus the category's position in Categories is the event ID.
const EventIDBase uint32 = 100

// EventPayload is what the Event Log sink reports for a record. ok is false when nothing is written (debug).
func EventPayload(r Record) (typ uint16, id uint32, category uint16, text string, ok bool) {
	idx := 0
	for i, c := range Categories {
		if c == r.Category {
			idx = i
		}
	}
	switch r.Level() {
	case Debug:
		return 0, 0, 0, "", false
	case Info:
		typ = EventInformation
	case Notice:
		typ = EventWarning
	default:
		typ = EventError
	}
	return typ, EventIDBase + uint32(idx), uint16(idx + 1), string(r.Category) + " " + r.Message(), true
}

// EventLogSink writes records to the Windows Application event log. A failure is swallowed.
// Writing needs no admin rights: an unregistered source is filed under Application by Windows.
type EventLogSink struct{ Source string }

func NewEventLogSink() *EventLogSink { return &EventLogSink{Source: EventSource} }

func (s *EventLogSink) Log(r Record) {
	typ, id, cat, text, ok := EventPayload(r)
	if !ok {
		return
	}
	_ = report(s.Source, typ, cat, id, text) // swallowed
}

// Multi fans a record out to several sinks.
type Multi []Sink

func (m Multi) Log(r Record) {
	for _, s := range m {
		s.Log(r)
	}
}

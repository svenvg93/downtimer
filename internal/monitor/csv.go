package monitor

import (
	"encoding/csv"
	"errors"
	"io"
	"io/fs"
	"os"
	"strconv"
	"time"
)

var csvHeader = []string{
	"#", "Target", "OutageStart", "OutageEnd", "DurationSeconds", "Duration", "MissedPings", "Reason", "Note",
	"ExternalIPBefore", "ExternalIPAfter", "ExternalIPChanged",
}

func outageRow(o *Outage, now time.Time) []string {
	end := "ongoing"
	if !o.End.IsZero() {
		end = o.End.Format(timeLayout)
	}
	after := o.IPAfter
	if o.IPPending {
		after = "checking"
	}
	d := o.Duration(now)
	return []string{
		strconv.Itoa(o.ID), o.Target, o.Start.Format(timeLayout), end,
		strconv.FormatFloat(d.Seconds(), 'f', 1, 64), fmtDur(d),
		strconv.Itoa(o.Missed), o.Reason, o.Note,
		o.IPBefore, after, ipChanged(o),
	}
}

// ipChanged is "yes" or "no" when both IPs are known, otherwise empty.
func ipChanged(o *Outage) string {
	if o.IPBefore == "" || o.IPAfter == "" || o.IPPending {
		return ""
	}
	if o.IPBefore != o.IPAfter {
		return "yes"
	}
	return "no"
}

func newCSVWriter(w io.Writer) *csv.Writer {
	cw := csv.NewWriter(w)
	cw.Comma = ';' // Excel with Dutch/European settings splits on ;
	return cw
}

// appendCSV adds one outage to the CSV file, with a header if the file is new.
func (m *Monitor) appendCSV(o *Outage) (err error) {
	_, statErr := os.Stat(m.csvPath)
	f, err := os.OpenFile(m.csvPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	rows := [][]string{outageRow(o, time.Now())}
	if errors.Is(statErr, fs.ErrNotExist) {
		rows = append([][]string{csvHeader}, rows...)
	}
	return newCSVWriter(f).WriteAll(rows)
}

// WriteAllCSV writes every outage of this session (including an ongoing one).
func (m *Monitor) WriteAllCSV(w io.Writer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	rows := [][]string{csvHeader}
	for _, o := range m.outages {
		rows = append(rows, outageRow(o, now))
	}
	return newCSVWriter(w).WriteAll(rows)
}

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/containrrr/shoutrrr"
	"github.com/containrrr/shoutrrr/pkg/types"
	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/dk"
	"github.com/robfig/cron"
	_ "golang.org/x/crypto/x509roots/fallback"
)

func main() {
	scheduler := cron.New()

	err := scheduler.AddFunc("0 45 8,10,12,14 * * *", run)
	if err != nil {
		panic(err)
	}

	scheduler.Start()

	select {}
}

func run() {
	c := workCalendar()
	if !c.IsWorkday(time.Now()) {
		return
	}

	edges, count, err := reviewRequests()
	if err != nil {
		panic(err)
	}

	if count <= 0 {
		return
	}

	str, err := format(edges, count)
	if err != nil {
		panic(err)
	}

	err = send(str)
	if err != nil {
		panic(err)
	}
}

const (
	christmasEve = 24
	newYearsEve  = 31
)

var errSend = errors.New("error sending notification")

func workCalendar() *cal.BusinessCalendar {
	calendar := cal.NewBusinessCalendar()

	calendar.AddHoliday(dk.Holidays...)

	calendar.AddHoliday(&cal.Holiday{
		Month: time.December,
		Day:   christmasEve,
		Func:  cal.CalcDayOfMonth,
	})

	calendar.AddHoliday(&cal.Holiday{
		Month: time.December,
		Day:   newYearsEve,
		Func:  cal.CalcDayOfMonth,
	})

	return calendar
}

func send(message string) error {
	services := os.Getenv("NOTIFY")

	notify, err := shoutrrr.CreateSender(strings.Split(services, ",")...)
	if err != nil {
		return fmt.Errorf("error creating notification sender(s): %w", err)
	}

	t := time.Now()
	params := types.Params{
		"topic": fmt.Sprintf("%d-%02d-%02d", t.Year(), t.Month(), t.Day()),
	}

	// Send returns one entry per service, and the entry is nil when
	// the service succeeded. errors.Join drops the nil entries.
	err = errors.Join(notify.Send(message, &params)...)
	if err != nil {
		return fmt.Errorf("%w: %w", errSend, err)
	}

	return nil
}

package handler

import (
	"encoding/xml"
	"github.com/ka74mi/iptv/internal/edcb"
	"testing"
	"time"
)

func TestGenerateXMLTV(t *testing.T) {
	c := testCatalog()
	start := time.Date(2026, 10, 28, 21, 0, 0, 0, time.FixedZone("JST", 9*3600))
	seis := []edcb.ServiceEventInfo{
		{ServiceInfo: c.Services[0], EventList: []edcb.EventInfo{
			{HasTime: true, StartTime: start, HasDuration: true, DurationSec: 1800, EventName: "ニュース & 天気", TextChar: "<概要>"},
			{HasTime: false, HasDuration: true, DurationSec: 60, EventName: "時刻なし"},
		}},
		{ServiceInfo: c.Services[1], EventList: []edcb.EventInfo{{HasTime: true, StartTime: start, HasDuration: true, DurationSec: 60}}},
	}
	b, err := GenerateXMLTV(seis, "http://h:8080", c.Logos)
	if err != nil {
		t.Fatal(err)
	}
	var tv xmlTV
	if err := xml.Unmarshal(b, &tv); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, b)
	}
	if len(tv.Channels) != 1 || tv.Channels[0].ID != "4.16625.101" ||
		tv.Channels[0].Icon == nil || tv.Channels[0].Icon.Src != "http://h:8080/logo/4/101.png" {
		t.Fatalf("channels = %+v", tv.Channels)
	}
	if len(tv.Programmes) != 1 {
		t.Fatalf("programmes = %+v", tv.Programmes)
	}
	p := tv.Programmes[0]
	if p.Start != "20261028210000 +0900" || p.Stop != "20261028213000 +0900" ||
		p.Channel != "4.16625.101" || p.Title != "ニュース & 天気" || p.Desc != "<概要>" {
		t.Fatalf("programme = %+v", p)
	}
}

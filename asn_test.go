package main

import (
	"geoip-mmdb/internal/dump"
	"github.com/oschwald/maxminddb-golang/v2"
	"net/netip"
	"testing"
)

func TestASN(t *testing.T) {
	cityReader, err := maxminddb.Open("GeoLite2-ASN.mmdb")
	if err != nil {
		t.Fatal(err)
	}
	record := &dump.City{}
	ipaddr, err := netip.ParseAddr("1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	err = cityReader.Lookup(ipaddr).Decode(record)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%v", record)
}

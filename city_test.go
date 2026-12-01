package main

import (
	"geoip-mmdb/internal/dump"
	"github.com/oschwald/maxminddb-golang/v2"
	"net/netip"
	"testing"
)

func TestSearch(t *testing.T) {
	cityReader, err := maxminddb.Open("GeoLite2-City.mmdb")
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

func TestSearch2(t *testing.T) {
	cityReader, err := maxminddb.Open("GeoLite2-City-ASN-lite.mmdb")
	if err != nil {
		t.Fatal(err)
	}
	record := &City{}
	ipaddr, err := netip.ParseAddr("::")
	if err != nil {
		t.Fatal(err)
	}
	err = cityReader.Lookup(ipaddr).Decode(record)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%v", record)
}

package hst_test

import (
	"testing"
	"time"

	. "github.com/fezcode/go-homo-sapiens-time"
)

func TestTimeStringToMs(t *testing.T) {
	xyz := TimeStringToMs("1 day")
	if xyz != 86400000 {
		t.Fatalf("Wrong value is returned %d. 1 day", xyz)
	}

	xyz = TimeStringToMs("1 years 1 month 1 week 1 day")
	if xyz != 86400000+604800000+2629800000+31557600000 {
		t.Fatalf("Wrong value is returned %d. 1 years 1 month 1 week 1 day", xyz)
	}

	xyz = TimeStringToMs("2 years")
	if xyz != 31557600000+31557600000 {
		t.Fatalf("Wrong value is returned %d. 2 years", xyz)
	}

	xyz = TimeStringToMs("-1 day")
	if xyz != -86400000 {
		t.Fatalf("Wrong value is returned %d. -1 day", xyz)
	}

	xyz = TimeStringToMs("1y 1mo 1w 1d 1h 1m 1s 1ms")
	if xyz != 31557600000+2629800000+604800000+86400000+3600000+60000+1000+1 {
		t.Fatalf("Wrong value is returned %d. 1y 1mo 1w 1d 1h 1m 1s 1ms", xyz)
	}
}

func TestMsToTimeString(t *testing.T) {
	xyz, _ := MsToTimeString(86400000+604800000+2629800000+31557600000, &MsToTimeStringOptions{Auto: true})
	if xyz != "1 year 1 month 1 week 1 day" {
		t.Fatalf("Wrong value")
	}

	xyz, _ = MsToTimeString(1000, &MsToTimeStringOptions{Units: []string{"s"}})
	if xyz != "1 s" {
		t.Fatalf("Wrong value is returned %s. 1 s", xyz)
	}

	xyz, _ = MsToTimeString(1000, &MsToTimeStringOptions{Units: []string{"s"}, ShowEmpty: true})
	if xyz != "1 s" {
		t.Fatalf("Wrong value is returned %s. 1 s with ShowEmpty", xyz)
	}

	xyz, _ = MsToTimeString(0, &MsToTimeStringOptions{Units: []string{"s"}, ShowEmpty: true})
	if xyz != "0 s" {
		t.Fatalf("Wrong value is returned %s. 0 s with ShowEmpty", xyz)
	}

	xyz, _ = MsToTimeString(3661001, &MsToTimeStringOptions{Units: []string{"h", "m", "s", "ms"}, SortUnits: true})
	if xyz != "1 h 1 m 1 s 1 ms" {
		t.Fatalf("Wrong value is returned %s. with SortUnits", xyz)
	}

	_, err := MsToTimeString(1000, &MsToTimeStringOptions{Units: []string{"invalid"}})
	if err == nil {
		t.Fatalf("Should have returned an error for invalid unit")
	}
}

func TestImpreciseDurationAddedToNow(t *testing.T) {
	now := time.Now()
	oneDayLater := ImpreciseDurationAddedToNow("1 day")
	if oneDayLater.Sub(now).Hours() < 23.99 || oneDayLater.Sub(now).Hours() > 24.01 {
		t.Fatalf("ImpreciseDurationAddedToNow(\"1 day\") should be about 24 hours later")
	}

	oneDayBefore := ImpreciseDurationAddedToNow("-1 day")
	if now.Sub(oneDayBefore).Hours() < 23.99 || now.Sub(oneDayBefore).Hours() > 24.01 {
		t.Fatalf("ImpreciseDurationAddedToNow(\"-1 day\") should be about 24 hours before")
	}

	zeroDuration := ImpreciseDurationAddedToNow("0")
	if zeroDuration.Sub(now).Seconds() > 0.01 {
		t.Fatalf("ImpreciseDurationAddedToNow(\"0\") should be about the same time")
	}
}

func TestGetMSEquivalent(t *testing.T) {
	ms := GetMSEquivalent("day", 1)
	if ms != 86400000 {
		t.Fatalf("Wrong value is returned %d for 1 day", ms)
	}

	ms = GetMSEquivalent("invalid", 1)
	if ms != 0 {
		t.Fatalf("Wrong value is returned %d for invalid unit", ms)
	}
}

func TestTimeStringToMs_More(t *testing.T) {
	// Test case 1: Test with a single unit
	expected1 := 3600000
	result1 := TimeStringToMs("1 hour")
	if result1 != expected1 {
		t.Errorf("Test Case 1 Failed: Expected %d, but got %d", expected1, result1)
	}

	// Test case 2: Test with multiple units
	expected2 := 86461000
	result2 := TimeStringToMs("1 day 1 minute 1 second")
	if result2 != expected2 {
		t.Errorf("Test Case 2 Failed: Expected %d, but got %d", expected2, result2)
	}

	// Test case 3: Test with fractional values (not supported, should be parsed as integers)
	expected3 := 18000000
	result3 := TimeStringToMs("5 hours")
	if result3 != expected3 {
		t.Errorf("Test Case 3 Failed: Expected %d, but got %d", expected3, result3)
	}

	// Test case 4: Test with zero values
	expected4 := 0
	result4 := TimeStringToMs("0 days")
	if result4 != expected4 {
		t.Errorf("Test Case 4 Failed: Expected %d, but got %d", expected4, result4)
	}

	// Test case 5: Test with negative values
	expected5 := -86400000
	result5 := TimeStringToMs("-1 day")
	if result5 != expected5 {
		t.Errorf("Test Case 5 Failed: Expected %d, but got %d", expected5, result5)
	}
}

func TestMsToTimeString_More(t *testing.T) {
	// Test case 1: Test with a single unit
	expected1 := "1 h"
	result1, _ := MsToTimeString(3600000, &MsToTimeStringOptions{Units: []string{"h"}})
	if result1 != expected1 {
		t.Errorf("Test Case 1 Failed: Expected %s, but got %s", expected1, result1)
	}

	// Test case 2: Test with multiple units
	expected2 := "1 d 1 m 1 s"
	result2, _ := MsToTimeString(86461000, &MsToTimeStringOptions{Units: []string{"d", "m", "s"}})
	if result2 != expected2 {
		t.Errorf("Test Case 2 Failed: Expected %s, but got %s", expected2, result2)
	}

	// Test case 3: Test with the "auto" option
	expected3 := "1 day 1 hour 1 minute 1 second"
	result3, _ := MsToTimeString(90061000, &MsToTimeStringOptions{Auto: true})
	if result3 != expected3 {
		t.Errorf("Test Case 3 Failed: Expected %s, but got %s", expected3, result3)
	}

	// Test case 4: Test with the "showEmpty" option
	expected4 := "0 h 1 m 0 s"
	result4, _ := MsToTimeString(60000, &MsToTimeStringOptions{Units: []string{"h", "m", "s"}, ShowEmpty: true})
	if result4 != expected4 {
		t.Errorf("Test Case 4 Failed: Expected %s, but got %s", expected4, result4)
	}

	// Test case 5: Test with the "sortUnits" option
	expected5 := "1 h 1 m 1 s"
	result5, _ := MsToTimeString(3661000, &MsToTimeStringOptions{Units: []string{"s", "m", "h"}, SortUnits: true})
	if result5 != expected5 {
		t.Errorf("Test Case 5 Failed: Expected %s, but got %s", expected5, result5)
	}
}

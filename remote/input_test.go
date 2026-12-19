package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestKeyboard(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		submit     bool
		want       []string
	}{
		{"insert", "a b&c=$x?d#!", false, []string{"text a b&c=$x?d#!"}},
		{"url", "https://tv.test/%s?v=1&x=a%20b", true, []string{"text https://tv.test/%", "text s?v=1&x=a%20b", "keyevent 66"}},
		{"enter", "", true, []string{"keyevent 66"}},
		{"empty", "", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			ic := InputController{keyboard: func(action, value string) error { got = append(got, action+" "+value); return nil }}
			if err := ic.TypeText(tc.text, tc.submit); err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("commands %v, err %v", got, err)
			}
		})
	}
}

func TestInvalidOrFailedTextNeverSubmits(t *testing.T) {
	ic := InputController{keyboard: func(action, value string) error {
		if action != "text" || value != "failed" {
			t.Fatalf("unexpected %q %q", action, value)
		}
		return errors.New("failed")
	}}
	for _, text := range []string{"failed", "Tiếng Việt", "one\ntwo", strings.Repeat("x", 2049), strings.Repeat("%s", 17)} {
		if ic.TypeText(text, true) == nil {
			t.Error("expected input error")
		}
	}
}

func TestEditKeysAndFallback(t *testing.T) {
	var got []string
	ic := InputController{keyboard: func(action, value string) error { got = append(got, value); return nil }}
	for _, name := range []string{"ok", "enter", "del", "space", "left"} {
		if _, err := ic.Tap(name); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := ic.LookupKey("enter"); ok {
		t.Fatal("Enter must not use vendor hold events")
	}
	if err := ic.KeyState(keyMap["left"], 0); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"23", "66", "67", "62", "21"}) {
		t.Fatal(got)
	}
}

func TestLatinIMEEnter(t *testing.T) {
	const common = "mCurId=com.android.inputmethod.latin/.LatinIME mCurFocusedWindow=editor "
	open := parseIME(common + "mImeWindowVis=Active|Visible mInputShown=true")
	hidden := parseIME(common + "mImeWindowVis= mInputShown=false")
	for _, tc := range []struct {
		name          string
		before, after imeState
		want          []string
		fail          bool
	}{
		{"visible", open, hidden, []string{"4", "66"}, false},
		{"hidden", hidden, hidden, []string{"66"}, false},
		{"lost focus", open, imeState{window: "other"}, []string{"4"}, true},
		{"other keyboard", imeState{visible: true, shown: true}, hidden, []string{"66"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			state := tc.before
			ic := InputController{keyboard: func(_, value string) error { got = append(got, value); state = tc.after; return nil }, readIME: func() (imeState, error) { return state, nil }}
			_, err := ic.Tap("enter")
			if (err != nil) != tc.fail || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%v %v", got, err)
			}
		})
	}
}

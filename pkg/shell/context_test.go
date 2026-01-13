package shell

import "testing"

func TestContextArgs(t *testing.T) {
	args := []string{"a", "b"}
	ctx := NewContext(args)

	gotArgs := ctx.Args()
	if !isEqualSlice(gotArgs, args) {
		t.Fatalf("expected [%v] but got [%v]", args, gotArgs)
	}
}

func TestSetAndGetMsg(t *testing.T){
	ctx := NewContext(nil)
	if ctx.Message() != "" {
		t.Fatalf("expected [%s] but got [%s]", "", ctx.Message())
	}

	msg := "my message"
	ctx.SetMessage(msg)
	if ctx.Message() != msg {
		t.Fatalf("expected [%s] but got [%s]", msg, ctx.Message())
	}
}

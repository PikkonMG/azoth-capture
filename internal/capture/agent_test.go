package capture

import (
	"strings"
	"testing"

	"azoth/capture/internal/hooks"
)

// A stand-in with the same shape as upstream's address table and key-log hook,
// with made-up bodies (the real file is AGPL and is not copied into this repo).
const ledgerStandIn = `(function () {
    const VAS = {
        SSL_read:    '0x1111',
        SSL_write:   '0x2222',
        nss_keylog:  '0x3333',
    };

    const SOMETHING_ELSE = 42;

    function hookSslWrite(addr) {
        attach(addr);
    }

    function hookKeylog(addr) {
        attach(addr, {
            onEnter: function () { record(); },
        });
    }

    const aRead   = nwRva(VAS.SSL_read);
    const aWrite  = nwRva(VAS.SSL_write);
    const aKeylog = nwRva(VAS.nss_keylog);
    report({
        ssl_read:           aRead.toString(),
        nss_keylog:         aKeylog.toString(),
        first16_ssl_read:   nwHexdump(aRead, 16),
        first16_nss_keylog: nwHexdump(aKeylog, 16),
    });
    hookSslWrite(aWrite);
    hookKeylog(aKeylog);
})();
`

// A stand-in with the same shape as upstream's _common.js head.
const commonStandIn = `const NW = {
    BASE_IDA: ptr("0x140000000"),
    MODULE_NAME: "NewWorld.exe",
    module: null,
};
`

func TestPatchCommonJS(t *testing.T) {
	got, err := patchCommonJS(commonStandIn, `nw "client".exe`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `MODULE_NAME: "nw \"client\".exe",`) || strings.Contains(got, `"NewWorld.exe"`) {
		t.Errorf("patched script:\n%s", got)
	}
	if !strings.Contains(got, `BASE_IDA: ptr("0x140000000")`) {
		t.Error("the patch changed more than the name")
	}
	if _, err := patchCommonJS("const NW = {};", "x.exe"); err == nil {
		t.Error("a script without MODULE_NAME was patched")
	}
}

func TestPatchLedgerJS(t *testing.T) {
	a := hooks.Addrs{SSLRead: 0xAAA1, SSLWrite: 0xBBB2}
	got, err := patchLedgerJS(ledgerStandIn, a)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"'0xAAA1'", "'0xBBB2'", "SOMETHING_ELSE = 42",
		"function hookSslWrite(addr)", "hookSslWrite(aWrite);", "first16_ssl_read:   nwHexdump(aRead, 16),"} {
		if !strings.Contains(got, want) {
			t.Errorf("patched script is missing %s", want)
		}
	}
	for _, gone := range []string{"0x1111", "0x2222", "0x3333", "nss_keylog", "Keylog", "record()"} {
		if strings.Contains(got, gone) {
			t.Errorf("patched script still has %s:\n%s", gone, got)
		}
	}
}

func TestPatchLedgerJSRefusesUnknownShape(t *testing.T) {
	if _, err := patchLedgerJS("(function(){ const OTHER = {}; })();", hooks.Addrs{}); err == nil {
		t.Fatal("expected an error when the address table is missing")
	}
	two := ledgerStandIn + ledgerStandIn
	if _, err := patchLedgerJS(two, hooks.Addrs{}); err == nil {
		t.Fatal("expected an error when the address table appears twice")
	}
	noCall := strings.Replace(ledgerStandIn, "    hookKeylog(aKeylog);\n", "", 1)
	if _, err := patchLedgerJS(noCall, hooks.Addrs{}); err == nil {
		t.Fatal("expected an error when the key-log hook call is missing")
	}
	extraUse := strings.Replace(ledgerStandIn, "const SOMETHING_ELSE = 42;", "const SOMETHING_ELSE = aKeylog;", 1)
	if _, err := patchLedgerJS(extraUse, hooks.Addrs{}); err == nil {
		t.Fatal("expected an error when the key-log address is used somewhere else")
	}
}

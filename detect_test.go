package color

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/assert"
)

func TestForcedColorLevelOverridesTerminal(t *testing.T) {
	is := assert.New(t)
	mockOsEnvByText("TERM=screen\nFORCE_COLOR=3", func() {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportTrueColor())
	})
	mockOsEnvByText("TERMINAL_EMULATOR=JetBrains-JediTerm\nFORCE_COLOR=2", func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
	})
}

func TestDetectColorLevel(t *testing.T) {
	is := assert.New(t)

	// "COLORTERM=truecolor"
	mockOsEnvByText("COLORTERM=truecolor", func() {
		is.True(IsSupportColor())
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportRGBColor())
		is.True(IsSupportTrueColor())
	})

	// "TERM=dumb" has no color capabilities and must not fall back to Level16
	mockOsEnvByText("TERM=dumb", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportColor())
		is.False(IsSupport256Color())
		is.False(IsSupportTrueColor())
	})

	// "TERM=dumb" also wins over a COLORTERM inherited from the outer terminal
	mockOsEnvByText("TERM=dumb\nCOLORTERM=truecolor", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportColor())
	})

	// but an explicit FORCE_COLOR still forces color on a dumb terminal
	mockOsEnvByText("TERM=dumb\nFORCE_COLOR=on", func() {
		is.Equal(Level16, DetectColorLevel())
		is.True(IsSupportColor())
	})

	// "FORCE_COLOR=on"
	mockOsEnvByText("FORCE_COLOR=on", func() {
		is.True(IsSupportColor())
		is.Equal(Level16, DetectColorLevel())
		is.False(IsSupportRGBColor())
		is.False(IsSupportTrueColor())
	})

	// "FORCE_COLOR=0" and "FORCE_COLOR=false" disable color, they do not force it
	mockOsEnvByText("TERM=dumb\nFORCE_COLOR=0", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportColor())
	})
	mockOsEnvByText("FORCE_COLOR=false", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportColor())
	})
	mockOsEnvByText("TERM=xterm-256color\nFORCE_COLOR=0", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportColor())
	})

	// "FORCE_COLOR=2" forces 256 colors, "FORCE_COLOR=3" forces true color
	mockOsEnvByText("FORCE_COLOR=2", func() {
		is.Equal(Level256, DetectColorLevel())
		is.True(IsSupport256Color())
	})
	mockOsEnvByText("FORCE_COLOR=3", func() {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportTrueColor())
	})

	// TERMINAL_EMULATOR=JetBrains-JediTerm
	mockOsEnvByText(`
TERM=xterm-256color
TERMINAL_EMULATOR=JetBrains-JediTerm
ZSH_TMUX_TERM=screen-256color
`, func() {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportRGBColor())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})
}

func TestIsDetectColorLevel_unix(t *testing.T) {
	if IsWindows() {
		t.Skip("skip on windows")
		return
	}
	is := assert.New(t)

	// no TERM env
	mockOsEnvByText("NO=none", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.False(IsSupport256Color())
		is.False(IsSupportColor())
	})

	mockOsEnvByText("TERM=not-exist-value", func() {
		is.Equal(Level16, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.False(IsSupport256Color())
		is.True(IsSupportColor())
	})

	mockOsEnvByText("TERM=xterm", func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupportColor())
	})

	mockOsEnvByText("TERM=screen-256color", func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupportColor())
	})

	mockOsEnvByText("TERM=not-exist-256color", func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupportColor())
	})

	mockOsEnvByText("WSL_DISTRO_NAME=Debian", func() {
		is.Equal(LevelNo, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.False(IsSupport256Color())
		is.False(IsSupportColor())
	})

	// TERM_PROGRAM=Terminus
	mockOsEnvByText(`
TERMINUS_PLUGINS=
TERM=xterm-256color
TERM_PROGRAM=Terminus
ZSH_TMUX_TERM=screen-256color
`, func() {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportRGBColor())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// -------- tests on macOS ---------

	// TERM_PROGRAM=Apple_Terminal
	mockOsEnvByText(`
TERM_PROGRAM=Apple_Terminal
TERM=xterm-256color
TERM_PROGRAM_VERSION=433
TERM_SESSION_ID=F17907FE-DCA5-488D-829B-7AFA8B323753
ZSH_TMUX_TERM=screen-256color
`, func() {
		// fmt.Println(os.Environ())
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=iTerm.app
	mockOsEnvByText(`
ITERM_PROFILE=Default
TERM_PROGRAM_VERSION=3.4.5beta1
TERM_PROGRAM=iTerm.app
LC_TERMINAL=iTerm2
TERM=xterm-256color
ZSH_TMUX_TERM=screen-256color
`, func() {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=iTerm.app invalid version
	mockOsEnvByText(`
ITERM_PROFILE=Default
TERM_PROGRAM_VERSION=xx.beta
TERM_PROGRAM=iTerm.app
LC_TERMINAL=iTerm2
TERM=xterm-256color
ZSH_TMUX_TERM=screen-256color
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=iTerm.app no version env
	mockOsEnvByText(`
ITERM_PROFILE=Default
TERM_PROGRAM=iTerm.app
LC_TERMINAL=iTerm2
TERM=xterm-256color
ZSH_TMUX_TERM=screen-256color
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// -------- tests on linux ---------
}

func TestIsDetectColorLevel_screen(t *testing.T) {
	if IsWindows() {
		return
	}
	is := assert.New(t)

	// COLORTERM=truecolor
	mockOsEnvByText(`
TERM=screen
COLORTERM=truecolor
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportRGBColor())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=Apple_Terminal use screen
	mockOsEnvByText(`
TERM_PROGRAM=Apple_Terminal
TERM=screen
TERM_PROGRAM_VERSION=433
TERM_SESSION_ID=F17907FE-DCA5-488D-829B-7AFA8B323753
ZSH_TMUX_TERM=screen-256color
`, func() {
		// fmt.Println(os.Environ())
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=iTerm.app use screen
	mockOsEnvByText(`
TERM=screen
TERMCAP=SC|screen|VT 100/ANSI X3.64 virtual terminal:\
LC_TERMINAL_VERSION=3.4.5beta1
ITERM_PROFILE=Default
TERM_PROGRAM_VERSION=3.4.5beta1
TERM_PROGRAM=iTerm.app
LC_TERMINAL=iTerm2
ZSH_TMUX_TERM=screen
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERM_PROGRAM=Terminus use screen
	mockOsEnvByText(`
TERM=screen
TERMCAP=SC|screen|VT 100/ANSI X3.64 virtual terminal:\
TERMINUS_PLUGINS=
TERM_PROGRAM=Terminus
ZSH_TMUX_TERM=screen
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})

	// TERMINAL_EMULATOR=JetBrains-JediTerm use screen
	mockOsEnvByText(`
TERM=screen
TERMCAP=SC|screen|VT 100/ANSI X3.64 virtual terminal:\
TERMINAL_EMULATOR=JetBrains-JediTerm
ZSH_TMUX_TERM=screen
`, func() {
		is.Equal(Level256, DetectColorLevel())
		is.False(IsSupportTrueColor())
		is.True(IsSupport256Color())
		is.True(IsSupport16Color())
		is.True(IsSupportColor())
	})
}

func TestIsDetectColorLevel_win(t *testing.T) {
	if !IsWindows() {
		t.Skip("skip test on non-windows")
		return
	}
	is := assert.New(t)
	// EnableDebug()
	// defer ResetDebug()

	// ConEmuANSI
	mockEnvValue("ConEmuANSI", "ON", func(_ string) {
		is.Equal(LevelRgb, DetectColorLevel())
		is.True(IsSupportColor())
		is.True(IsSupport256Color())
		is.True(IsSupportTrueColor())
	})

	// WSL_DISTRO_NAME=Debian
	mockEnvValue("WSL_DISTRO_NAME", "Debian", func(_ string) {
		is.True(IsSupportColor())
	})

	// ANSICON
	mockEnvValue("ANSICON", "189x2000 (189x43)", func(_ string) {
		is.True(IsSupportColor())
		// is.Equal(Level256, DetectColorLevel())
		// is.Equal("TERM=xterm-256color", SupColorMark())
	})

	// TERM=screen
	mockOsEnvByText(`
COLORTERM=24bit
TERM=screen
`, func() {
		lv := DetectColorLevel()
		is.Eq(Level256, lv)
	})

	mockOsEnvByText(`
FORCE_COLOR=ON
TERM=xterm-256color
`, func() {
		lv := DetectColorLevel()
		is.Eq(Level256, lv)
	})

	mockOsEnvByText(`
TERM_PROGRAM=Terminus
`, func() {
		lv := DetectColorLevel()
		is.Eq(LevelRgb, lv)
	})

	mockOsEnvByText(`
TERM_PROGRAM=Apple_Terminal
`, func() {
		lv := DetectColorLevel()
		is.Eq(Level256, lv)
	})

	mockOsEnvByText(`
TERM_PROGRAM=iTerm.app
TERM_PROGRAM_VERSION=4.5
`, func() {
		lv := DetectColorLevel()
		is.Eq(Level256, lv)
	})
}

func TestDetectColorLevel_wsl(t *testing.T) {
	is := assert.New(t)

	oldFile := procVersionFile
	defer func() {
		procVersionFile = oldFile
		// Reset the cached result as well as the "already checked" flag: with the
		// flag alone, a later call that cannot read /proc/version kept returning
		// this test's WSL result (see TestDetectWSL_notKeptAfterWSLTest).
		detectedWSL, isWSL = false, false
	}()

	versions := map[string]string{
		"WSL1": "Linux version 4.4.0-19041-Microsoft (Microsoft@Microsoft.com) (gcc version 5.4.0 (GCC) ) #488-Microsoft Mon Sep 01 13:43:00 PST 2020",
		"WSL2": "Linux version 5.15.153.1-microsoft-standard-WSL2 (root@localhost) (gcc (GCC) 12.2.0) #1 SMP",
	}
	for name, version := range versions {
		procVersionFile = filepath.Join(t.TempDir(), "version")
		is.Nil(os.WriteFile(procVersionFile, []byte(version), 0644))
		detectedWSL = false

		mockOsEnvByText("WSL_DISTRO_NAME=Debian\nTERM=xterm-256color", func() {
			// the WSL check is cached after the first call, later calls must agree
			is.Equal(LevelRgb, DetectColorLevel(), name)
			is.Equal(LevelRgb, DetectColorLevel(), name)
		})
	}
}

// TestDetectWSL_notKeptAfterWSLTest runs after TestDetectColorLevel_wsl in this
// file: that test must not leave its cached WSL result behind for a later call
// that cannot read /proc/version.
func TestDetectWSL_notKeptAfterWSLTest(t *testing.T) {
	is := assert.New(t)

	oldFile, oldDetected, oldWSL := procVersionFile, detectedWSL, isWSL
	defer func() {
		procVersionFile = oldFile
		detectedWSL, isWSL = oldDetected, oldWSL
	}()

	procVersionFile = filepath.Join(t.TempDir(), "missing")
	detectedWSL = false
	is.False(detectWSL())
}

func TestDetectColorLevel_concurrentWSL(t *testing.T) {
	oldFile, oldDetected, oldWSL := procVersionFile, detectedWSL, isWSL
	t.Cleanup(func() {
		procVersionFile = oldFile
		detectedWSL, isWSL = oldDetected, oldWSL
	})
	procVersionFile = filepath.Join(t.TempDir(), "version")
	if err := os.WriteFile(procVersionFile, []byte("Linux version 5.15.153.1-microsoft-standard-WSL2"), 0644); err != nil {
		t.Fatal(err)
	}
	detectedWSL, isWSL = false, false
	t.Setenv("WSL_DISTRO_NAME", "Debian")
	t.Setenv("TERM", "screen")

	const callers = 16
	start := make(chan struct{})
	levels := make(chan Level, callers)
	for i := 0; i < callers; i++ {
		go func() {
			<-start
			levels <- DetectColorLevel()
		}()
	}
	close(start)
	for i := 0; i < callers; i++ {
		if level := <-levels; level != LevelRgb {
			t.Errorf("DetectColorLevel() = %v, want %v", level, LevelRgb)
		}
	}
}

package execx_test

import (
	"testing"

	"berquerant/install-via-git-go/execx"
	"github.com/stretchr/testify/assert"
)

func TestEnvExpand(t *testing.T) {
	tests := []struct {
		name   string
		env    execx.Env
		target string
		want   string
	}{
		{
			name:   "simple variable",
			env:    execx.EnvFromMap(map[string]string{"FOO": "bar"}),
			target: "x-${FOO}-y",
			want:   "x-bar-y",
		},
		{
			name:   "chained expansion",
			env:    execx.EnvFromSlice([]string{"A=1", "B=$A/2", "C=${B}/3"}),
			target: "$C",
			want:   "1/2/3",
		},
		{
			name:   "missing variables keep original syntax",
			env:    execx.EnvFromMap(map[string]string{"KNOWN": "ok"}),
			target: "$KNOWN $UNKNOWN ${ALSO_UNKNOWN}",
			want:   "ok $UNKNOWN ${ALSO_UNKNOWN}",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.env.Expand(tc.target))
		})
	}
}

func TestEnvSetOverwriteExpands(t *testing.T) {
	env := execx.EnvFromMap(map[string]string{"PATH": "/usr/bin"})
	env.Set("PATH", "$PATH:/usr/local/bin")
	v, ok := env.Get("PATH")
	assert.True(t, ok)
	assert.Equal(t, "/usr/bin:/usr/local/bin", v)
}

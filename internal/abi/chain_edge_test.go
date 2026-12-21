package abi_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/soroworks/soroprobe/internal/abi"
)

func TestCodeEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantErr bool
	}{
		{
			name:    "empty input",
			input:   []byte{},
			wantErr: true,
		},
		{
			name:    "invalid code bytes",
			input:   []byte{0x00, 0x01, 0x02},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		fn := tt.name
		t.Run(fn, func(t *testing.T) {
			_, err := abi.ParseCode(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

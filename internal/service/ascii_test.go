package service

import (
	"os"
	"reflect"
	"testing"
)

func TestFont_AsciiString(t *testing.T) {
	type fields struct {
		fontName string
		body     [][]string
	}
	type args struct {
		text string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "valid_ascii_string",
			fields: fields{
				fontName: "standard",
				body: [][]string{
					{
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
					},
				},
			},
			args:    args{" "},
			want:    "      \n      \n      \n      \n      \n      \n      \n      \n",
			wantErr: false,
		},
		{
			name: "empty_string",
			fields: fields{
				fontName: "standard",
				body:     [][]string{},
			},
			args:    args{""},
			want:    "",
			wantErr: false,
		},
		{
			name: "one_newline",
			fields: fields{
				fontName: "standard",
				body:     [][]string{},
			},
			args:    args{"\\n"},
			want:    "\n",
			wantErr: false,
		},
		{
			name: "multiple_newlines",
			fields: fields{
				fontName: "standard",
				body:     [][]string{},
			},
			args:    args{"\\n\\n\\n"},
			want:    "\n\n\n",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Font{
				fontName: tt.fields.fontName,
				body:     tt.fields.body,
			}
			got, err := f.AsciiString(tt.args.text)
			if (err != nil) != tt.wantErr {
				t.Errorf("Font.AsciiString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Font.AsciiString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewFont(t *testing.T) {
	type args struct {
		fontName string
		file     *os.File
	}
	tests := []struct {
		name    string
		args    args
		want    *Font
		wantErr bool
	}{
		{
			name:    "input_file_is_nil",
			args:    args{fontName: "assets/standard.txt", file: nil},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "input_font_name_is_nil",
			args:    args{fontName: "", file: nil},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewFont(tt.args.fontName, tt.args.file)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewFont() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewFont() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFont_GetChar(t *testing.T) {
	type fields struct {
		fontName string
		body     [][]string
	}
	type args struct {
		r rune
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   []string
	}{
		{
			name: "get_valid_char",
			fields: fields{
				fontName: "standard",
				body: [][]string{
					{
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
						"      ",
					},
				},
			},
			args: args{r: ' '},
			want: []string{
				"      ",
				"      ",
				"      ",
				"      ",
				"      ",
				"      ",
				"      ",
				"      ",
			},
		},
		{
			name: "index_out_of_max_range",
			fields: fields{
				fontName: "standard",
				body:     [][]string{},
			},
			args: args{r: maxAsciiChar + 1},
			want: nil,
		},
		{
			name: "index_out_of_min_range",
			fields: fields{
				fontName: "standard",
				body:     [][]string{},
			},
			args: args{r: asciiSpace - 1},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Font{
				fontName: tt.fields.fontName,
				body:     tt.fields.body,
			}
			if got := f.GetChar(tt.args.r); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Font.GetChar() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplitByNewline(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "splitted_by_newline",
			args: args{s: "Hello\nThere"},
			want: []string{"Hello", "There"},
		},
		{
			name: "two_newlines",
			args: args{s: "\n\n"},
			want: []string{"", ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SplitByNewline(tt.args.s); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitByNewline() = %v, want %v", got, tt.want)
			}
		})
	}
}

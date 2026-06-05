package flagtags

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/urfave/cli/v3"
)

// flagCmpOpts allows comparing cli.Flag values from urfave/cli/v3, which carry
// unexported internal state and wrap env vars in an unexported value source.
var flagCmpOpts = cmp.Options{
	cmpopts.IgnoreUnexported(
		cli.StringFlag{}, cli.IntFlag{}, cli.BoolFlag{}, cli.Float64Flag{},
		cli.StringSliceFlag{}, cli.IntSliceFlag{}, cli.Float64SliceFlag{},
	),
	cmp.Transformer("EnvKeys", func(vsc cli.ValueSourceChain) []string {
		return vsc.EnvKeys()
	}),
}

type NilInterface interface{}

func Test_ParseFlags_Validation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		in        interface{}
		wantFlags []cli.Flag
		wantErr   error
	}{
		{"nil reference", nil, nil, ErrNilValue},
		{"interface containing nil", NilInterface(nil), nil, ErrNilValue},
		{"argument must be pointer", struct{}{}, nil, ErrMustBePtr},
		{"map should return invalid struct", &map[string]bool{}, nil, ErrInvalidStruct},
		{
			"private field should err",
			&struct {
				name string `name:"a" env:"b"`
			}{"a"},
			nil,
			ErrPrivateField,
		},
		{
			"nil struct pointer should err",
			&struct {
				Config *struct {
					Value string
				}
			}{Config: nil},
			nil,
			ErrNilStructPtr,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotFlags, gotErr := ParseFlags(tc.in)
			if !errors.Is(gotErr, tc.wantErr) {
				t.Errorf("expected err: %v, got: %v", tc.wantErr, gotErr)
			}
			if !cmp.Equal(gotFlags, tc.wantFlags, flagCmpOpts) {
				t.Errorf("expected flags did not match result\n%v", cmp.Diff(tc.wantFlags, gotFlags, flagCmpOpts))
			}
		})
	}
}

func Test_ParseFlags(t *testing.T) {
	var testStruct struct {
		S           string  `name:"s" env:"S" value:"s" usage:"S"`
		I           int     `name:"i" env:"I" value:"1" usage:"I"`
		B           bool    `name:"b" env:"B" value:"true" usage:"B"`
		F64         float64 `name:"f64" env:"F64" value:"0.5" usage:"F64"`
		HostURL     string
		GRPCEnabled bool
		Nested      struct {
			A            string `value:"aa"` // --nested-a / NESTED_A
			LogLevel     string // --nested-log-level / NESTED_LOG_LEVEL
			OutputFormat string `name:"output-format"` // --nested-output-format / NESTED_OUTPUT_FORMAT
			DoubleNested struct {
				CertPath    string `name:"path" value:"mypath"` // --nested-double-path / NESTED_DOUBLE_PATH
				AnotherPath string // --nested-double-anotherpath / NESTED_DOUBLE_ANOTHER_PATH
			} `name:"double"`
		}
		PtrStruct *struct {
			Value string `value:"ptrval"` // --ptr-struct-value / PTR_STRUCT_VALUE
		}
	}

	// Initialize the pointer struct
	testStruct.PtrStruct = &struct {
		Value string `value:"ptrval"`
	}{}

	expected := []cli.Flag{
		&cli.StringFlag{
			Name:        "s",
			Sources:     cli.EnvVars("S"),
			Value:       "s",
			Destination: &testStruct.S,
			Usage:       "S",
		},
		&cli.IntFlag{
			Name:        "i",
			Sources:     cli.EnvVars("I"),
			Value:       1,
			Destination: &testStruct.I,
			Usage:       "I",
		},
		&cli.BoolFlag{
			Name:        "b",
			Sources:     cli.EnvVars("B"),
			Value:       true,
			Destination: &testStruct.B,
			Usage:       "B",
		},
		&cli.Float64Flag{
			Name:        "f64",
			Sources:     cli.EnvVars("F64"),
			Value:       0.5,
			Destination: &testStruct.F64,
			Usage:       "F64",
		},
		&cli.StringFlag{
			Name:        "host-url",
			Sources:     cli.EnvVars("HOST_URL"),
			Value:       "",
			Destination: &testStruct.HostURL,
			Usage:       "",
		},
		&cli.BoolFlag{
			Name:        "grpc-enabled",
			Sources:     cli.EnvVars("GRPC_ENABLED"),
			Value:       false,
			Destination: &testStruct.GRPCEnabled,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "nested-a",
			Sources:     cli.EnvVars("NESTED_A"),
			Value:       "aa",
			Destination: &testStruct.Nested.A,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "nested-log-level",
			Sources:     cli.EnvVars("NESTED_LOG_LEVEL"),
			Value:       "",
			Destination: &testStruct.Nested.LogLevel,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "nested-output-format",
			Sources:     cli.EnvVars("NESTED_OUTPUT_FORMAT"),
			Value:       "",
			Destination: &testStruct.Nested.OutputFormat,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "nested-double-path",
			Sources:     cli.EnvVars("NESTED_DOUBLE_PATH"),
			Value:       "mypath",
			Destination: &testStruct.Nested.DoubleNested.CertPath,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "nested-double-another-path",
			Sources:     cli.EnvVars("NESTED_DOUBLE_ANOTHER_PATH"),
			Value:       "",
			Destination: &testStruct.Nested.DoubleNested.AnotherPath,
			Usage:       "",
		},
		&cli.StringFlag{
			Name:        "ptr-struct-value",
			Sources:     cli.EnvVars("PTR_STRUCT_VALUE"),
			Value:       "ptrval",
			Destination: &testStruct.PtrStruct.Value,
			Usage:       "",
		},
	}

	flags, err := ParseFlags(&testStruct)
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !cmp.Equal(flags, expected, flagCmpOpts) {
		t.Errorf("parsed flags did not match expected, got/want\n%v",
			cmp.Diff(expected, flags, flagCmpOpts),
		)
	}
}

func Test_ParseFlagsWithOpts(t *testing.T) {
	type testCase struct {
		name string
		s    interface{}
		opts Options
		want []cli.Flag
	}

	var testStruct struct {
		HostURL string
	}

	cases := []testCase{
		{
			name: "EnvPrefix=lc",
			s:    &testStruct,
			opts: Options{
				EnvPrefix: "lc",
			},
			want: []cli.Flag{
				&cli.StringFlag{
					Name:        "host-url",
					Sources:     cli.EnvVars("lcHOST_URL"),
					Value:       "",
					Destination: &testStruct.HostURL,
					Usage:       "",
				},
			},
		},
		{
			name: "EnvPrefix=MYAPP_",
			s:    &testStruct,
			opts: Options{
				EnvPrefix: "MYAPP_",
			},
			want: []cli.Flag{
				&cli.StringFlag{
					Name:        "host-url",
					Sources:     cli.EnvVars("MYAPP_HOST_URL"),
					Value:       "",
					Destination: &testStruct.HostURL,
					Usage:       "",
				},
			},
		},
		{
			name: "FlagPrefix=myapp-",
			s:    &testStruct,
			opts: Options{
				FlagPrefix: "myapp-",
			},
			want: []cli.Flag{
				&cli.StringFlag{
					Name:        "myapp-host-url",
					Sources:     cli.EnvVars("HOST_URL"),
					Value:       "",
					Destination: &testStruct.HostURL,
					Usage:       "",
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseFlagsWithOpts(tc.s, tc.opts)
			if err != nil {
				t.Fatalf("expected nil error, got: %v", err)
			}
			if !cmp.Equal(got, tc.want, flagCmpOpts) {
				t.Errorf(
					"parsed flags did not match expected, got/want\n%v",
					cmp.Diff(got, tc.want, flagCmpOpts),
				)
			}
		})
	}
}

func Test_ParseFlags_EmbeddedStruct(t *testing.T) {
	type E1 struct {
		A string `name:"a"`
	}
	type E2 struct {
		B string `name:"b"`
	}

	type T struct {
		E1
		*E2
	}

	testStruct := T{
		E2: &E2{},
	}

	expected := []cli.Flag{
		&cli.StringFlag{
			Name:        "a",
			Destination: &testStruct.A,
			Sources:     cli.EnvVars("A"),
		},
		&cli.StringFlag{
			Name:        "b",
			Destination: &testStruct.B,
			Sources:     cli.EnvVars("B"),
		},
	}

	flags, err := ParseFlags(&testStruct)
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !cmp.Equal(flags, expected, flagCmpOpts) {
		t.Errorf("parsed flag did not match expected, got/want\n%v", cmp.Diff(expected, flags, flagCmpOpts))
	}
}

func Test_ParseFlags_Slices(t *testing.T) {
	var testStruct struct {
		Tags    []string  `name:"tags" env:"TAGS" value:"a,b,c" usage:"Tags"`
		Ports   []int     `name:"ports" value:"80,443"`
		Weights []float64 `value:"0.5,1.5"`
		Hosts   []string  // no default -> empty slice
	}

	expected := []cli.Flag{
		&cli.StringSliceFlag{
			Name:        "tags",
			Sources:     cli.EnvVars("TAGS"),
			Value:       []string{"a", "b", "c"},
			Destination: &testStruct.Tags,
			Usage:       "Tags",
		},
		&cli.IntSliceFlag{
			Name:        "ports",
			Sources:     cli.EnvVars("PORTS"),
			Value:       []int{80, 443},
			Destination: &testStruct.Ports,
		},
		&cli.Float64SliceFlag{
			Name:        "weights",
			Sources:     cli.EnvVars("WEIGHTS"),
			Value:       []float64{0.5, 1.5},
			Destination: &testStruct.Weights,
		},
		&cli.StringSliceFlag{
			Name:        "hosts",
			Sources:     cli.EnvVars("HOSTS"),
			Destination: &testStruct.Hosts,
		},
	}

	flags, err := ParseFlags(&testStruct)
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !cmp.Equal(flags, expected, flagCmpOpts) {
		t.Errorf("parsed flags did not match expected, got/want\n%v", cmp.Diff(expected, flags, flagCmpOpts))
	}
}

func Test_ParseFlags_UnsupportedSlice(t *testing.T) {
	testStruct := struct {
		Flags []bool
	}{}

	_, err := ParseFlags(&testStruct)
	if !errors.Is(err, ErrNotSupported) {
		t.Errorf("expected ErrNotSupported, got: %v", err)
	}
}

func Test_toSnakeCase(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"already_snake", "already_snake"},
		{"A", "a"},
		{"AA", "aa"},
		{"AaAa", "aa_aa"},
		{"HTTPRequest", "http_request"},
		{"BatteryLifeValue", "battery_life_value"},
		{"Id0Value", "id0_value"},
		{"ID0Value", "id0_value"},
	}
	for _, test := range tests {
		have := toSnakeCase(test.input)
		if have != test.want {
			t.Errorf("input=%q:\nhave: %q\nwant: %q", test.input, have, test.want)
		}
	}
}

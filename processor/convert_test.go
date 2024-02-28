package processor

import (
	"reflect"
	"testing"
)

func Test_convert(t *testing.T) {
	type args struct {
		ddlStr string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "1",
			args: args{
				ddlStr: "-- auto-generated definition\ncreate table organizations\n(\n    organization_id              STRING(32) not null\n        constraint PRIMARY_KEY\n        primary key,\n    custom_domain                STRING(256)\n        constraint organizations_by_custom_domain_unique\n        unique,\n    cloudflare_hostname_id       STRING(36),\n    created_at                   TIMESTAMP(35) not null,\n    updated_at                   TIMESTAMP(35) not null,\n    iframe_host_white_list       ARRAY<STRING(256) >,\n    iframe_allow_all_host        BOOL(0),\n    enable_custom_domain         BOOL(0),\n    default_tracking_page_id     STRING(32),\n    enable_apple_wallet          BOOL(0),\n    apple_wallet_banner_position STRING(32),\n    allow_enable_mkt_sms         BOOL(0),\n    mkt_sms_default_disclaimer   STRING(2621440)\n);",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convert(tt.args.ddlStr)
		})
	}
}

func Test_removeNote(t *testing.T) {
	type args struct {
		strArray []string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "1",
			args: args{
				strArray: []string{
					" 1",
					"2",
					"--3",
					" --4",
				},
			},
			want: []string{
				" 1",
				"2",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeNote(tt.args.strArray); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("removeNote() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_removeUnlessStr(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "1",
			args: args{
				str: "123123(",
			},
			want: "",
		},
		{
			name: "2",
			args: args{
				str: "123123(111aaa",
			},
			want: "111aaa",
		},
		{

			name: "3",
			args: args{
				str: "1231231111aaa",
			},
			want: "1231231111aaa",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeUnlessStrFromBeginDDL(tt.args.str); got != tt.want {
				t.Errorf("removeUnlessStrFromBeginDDL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_removeUnlessStrFromEndDDL(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "1",
			args: args{
				str: "123123)",
			},
			want: "123123",
		},
		{
			name: "2",
			args: args{
				str: "123123)111aaa",
			},
			want: "123123",
		},
		{

			name: "3",
			args: args{
				str: "1231231111aaa",
			},
			want: "1231231111aaa",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeUnlessStrFromEndDDL(tt.args.str); got != tt.want {
				t.Errorf("removeUnlessStrFromEndDDL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getTableName(t *testing.T) {
	type args struct {
		spannerField string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "1",
			args: args{
				spannerField: "asdjiodas create table xxx",
			},
			want:    "xxx",
			wantErr: false,
		},
		{
			name: "2",
			args: args{
				spannerField: "create table xxx",
			},
			want:    "xxx",
			wantErr: false,
		},
		{
			name: "3",
			args: args{
				spannerField: "create                        table          xxx                             ",
			},
			want:    "xxx",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getTableName(tt.args.spannerField)
			if (err != nil) != tt.wantErr {
				t.Errorf("getTableName() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("getTableName() got = %v, want %v", got, tt.want)
			}
		})
	}
}

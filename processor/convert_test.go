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
				ddlStr: "CREATE TABLE trackings (\n  tracking_id STRING(36) NOT NULL,\n  mongo_tracking_id STRING(24),\n  user_id STRING(36) NOT NULL,\n  slug STRING(256) NOT NULL,\n  tracked_count INT64,\n  tracking_number STRING(256) NOT NULL,\n  delivery_days INT64,\n  insurance_amount FLOAT64,\n  insurance_currency STRING(24),\n  weight_value FLOAT64,\n  weight_unit STRING(24),\n  preferred_language STRING(36),\n  additional_fields STRING(2048),\n  user_tracking_key_hash STRING(36) NOT NULL,\n  service_type_name STRING(128),\n  service_type_code STRING(128),\n  signature_image STRING(2083),\n  signature_name STRING(2048),\n  note STRING(8192),\n  forward_shipment BOOL,\n  latest_substatus STRING(512) NOT NULL,\n  latest_status STRING(512) NOT NULL,\n  active BOOL NOT NULL,\n  source STRING(512) NOT NULL,\n  supports_last_mile_tracking BOOL,\n  package_count INT64,\n  courier_destination_country STRING(24),\n  courier_origin_country STRING(24),\n  references STRING(MAX),\n  event_delivered_date STRING(10),\n  event_delivered_time STRING(10),\n  event_delivered_utc_offset FLOAT64,\n  event_rescheduled_delivery_date STRING(10),\n  event_rescheduled_delivery_time STRING(10),\n  event_rescheduled_delivery_utc_offset FLOAT64,\n  event_scheduled_delivery_date STRING(10),\n  event_scheduled_delivery_time STRING(10),\n  event_scheduled_delivery_utc_offset FLOAT64,\n  event_pickup_date STRING(10),\n  event_pickup_time STRING(10),\n  event_pickup_utc_offset FLOAT64,\n  event_fulfillment_date STRING(10),\n  event_fulfillment_time STRING(10),\n  event_fulfillment_utc_offset FLOAT64,\n  event_order_date STRING(10),\n  event_order_time STRING(10),\n  event_order_utc_offset FLOAT64,\n  created_at TIMESTAMP NOT NULL OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  updated_at TIMESTAMP NOT NULL OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  user_destination_country STRING(24),\n  title STRING(256),\n  user_origin_country STRING(24),\n  destination_courier_slug STRING(36),\n  custom_fields STRING(MAX),\n  source_info STRING(1024),\n  last_updated_at TIMESTAMP OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  delivery_type STRING(24),\n  order_promised_delivery_date STRING(10),\n  pickup_location STRING(256),\n  pickup_note STRING(1024),\n  shipping_method STRING(512),\n  legacy_tracking_id STRING(36),\n  retrack_count INT64,\n  user_marked_as_completed STRING(32),\n  courier_pickup_location STRING(256),\n  courier_app_id STRING(32),\n  first_crawl_result_created_at TIMESTAMP OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  first_crawl_result_code INT64,\n  refreshed_at TIMESTAMP OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  next_couriers STRING(MAX),\n  slug_source STRING(32),\n  slug_history ARRAY<STRING(256)>,\n  user_destination_address STRING(MAX),\n  event_specific_promised_delivery STRING(256),\n  event_min_promised_delivery STRING(256),\n  event_max_promised_delivery STRING(256),\n  first_estimated_delivery STRING(2048),\n  slug_group STRING(64),\n  event_estimated_delivery STRING(256),\n  courier_delivery_type STRING(512),\n  package_type STRING(512),\n  credentials STRING(MAX),\n  user_origin_address STRING(MAX),\n  courier_origin_address STRING(MAX),\n  courier_destination_address STRING(MAX),\n  aftership_estimated_delivery_date STRING(MAX),\n  checkpoints_ordering ARRAY<STRING(36)>,\n  schedule_version INT64,\n  shipment_tag_ids ARRAY<STRING(32)>,\n  latest_estimated_delivery STRING(512),\n  proof_of_delivery STRING(MAX),\n  tracking_number_type STRING(256),\n  user_service_type STRING(512),\n  couriers_detection_id STRING(32),\n  schedule_info STRING(128),\n  pending_reason STRING(128),\n  shipment_dimensions STRING(128),\n  delivery_confirmation STRING(64),\n  latest_estimated_delivery_updated_at TIMESTAMP OPTIONS (\n    allow_commit_timestamp = true\n  ),\n  transit_time INT64,\n  event_ship STRING(256),\n  multiple_piece_shipment_type STRING(32),\n  return_shipment BOOL,\n  event_scheduled_pickup STRING(256),\n  carbon_emissions STRING(MAX),\n  courier_return_to_sender BOOL,\n  location_id STRING(32),\n  pickup_time INT64,\n  processing_time INT64,\n  migration_status INT64,\n) PRIMARY KEY(tracking_id), ROW DELETION POLICY (OLDER_THAN(created_at, INTERVAL 121 DAY));;",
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

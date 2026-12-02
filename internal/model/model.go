// Unless explicitly stated otherwise all files in this repository are licensed under the Apache License, Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2026 Datadog, Inc.

package model

type Options struct {
	IsCertified *bool  `json:"-" yaml:"is_certified,omitempty"`
	UpgradeMode string `json:"-" yaml:"upgrade_mode,omitempty"`
	ForceDelete bool   `json:"-" yaml:"force_delete,omitempty"`
}

func (o Options) WithDefaults() Options {
	if o.IsCertified == nil {
		isCertified := true
		o.IsCertified = &isCertified
	}
	if o.UpgradeMode == "" {
		o.UpgradeMode = "none"
	}
	return o
}

func (o Options) Certified() bool {
	return *o.WithDefaults().IsCertified
}

func (o Options) EqualWithDefaults(other Options) bool {
	left := o.WithDefaults()
	right := other.WithDefaults()
	return left.Certified() == right.Certified() &&
		left.UpgradeMode == right.UpgradeMode &&
		left.ForceDelete == right.ForceDelete
}

type SyncConfig struct {
	SchemaVersion          Integer                 `json:"schema_version" yaml:"schema_version"`
	SyncTag                string                  `json:"sync_tag" yaml:"sync_tag"`
	ReferenceURL           string                  `json:"reference_url,omitempty" yaml:"reference_url,omitempty"`
	WarehouseConnectionID  string                  `json:"warehouse_connection_id,omitempty" yaml:"warehouse_connection_id,omitempty"`
	WarehouseMetricSources []WarehouseMetricSource `json:"warehouse_metric_sources,omitempty" yaml:"warehouse_metric_sources,omitempty"`
	Metrics                []Metric                `json:"metrics,omitempty" yaml:"metrics,omitempty"`
	// MetricCollections is the complete desired set of collections for the sync tag.
	// Nil and empty both serialize as an omitted key, which the server treats as
	// "no desired collections".
	MetricCollections []MetricCollection `json:"metric_collections,omitempty" yaml:"metric_collections,omitempty"`
	Options           Options            `json:"-" yaml:"options,omitempty"`
}

type WarehouseMetricSource struct {
	SyncID                     string              `json:"sync_id" yaml:"sync_id"`
	ExistingID                 string              `json:"existing_id,omitempty" yaml:"existing_id,omitempty"`
	UpgradeByName              bool                `json:"upgrade_by_name,omitempty" yaml:"upgrade_by_name,omitempty"`
	Name                       string              `json:"name" yaml:"name"`
	Description                string              `json:"description,omitempty" yaml:"description,omitempty"`
	SQL                        string              `json:"sql" yaml:"sql"`
	TimestampColumn            string              `json:"timestamp_column" yaml:"timestamp_column"`
	AdditionalTimestampColumns []string            `json:"additional_timestamp_columns,omitempty" yaml:"additional_timestamp_columns,omitempty"`
	DatePartitionColumn        string              `json:"date_partition_column,omitempty" yaml:"date_partition_column,omitempty"`
	ReferenceURL               string              `json:"reference_url,omitempty" yaml:"reference_url,omitempty"`
	WarehouseConnectionID      string              `json:"warehouse_connection_id,omitempty" yaml:"warehouse_connection_id,omitempty"`
	ForceRebuildAlways         bool                `json:"force_rebuild_always,omitempty" yaml:"force_rebuild_always,omitempty"`
	SubjectTypes               []SourceSubjectType `json:"subject_types,omitempty" yaml:"subject_types,omitempty"`
	Measures                   []Measure           `json:"measures,omitempty" yaml:"measures,omitempty"`
	Properties                 []Property          `json:"properties,omitempty" yaml:"properties,omitempty"`
}

type SourceSubjectType struct {
	Name       string `json:"name" yaml:"name"`
	ColumnName string `json:"column_name" yaml:"column_name"`
}

type Measure struct {
	SyncID      string `json:"sync_id" yaml:"sync_id"`
	Name        string `json:"name" yaml:"name"`
	ColumnName  string `json:"column_name" yaml:"column_name"`
	ColumnType  string `json:"column_type" yaml:"column_type"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type Property struct {
	SyncID      string `json:"sync_id" yaml:"sync_id"`
	Name        string `json:"property_name" yaml:"property_name"`
	ColumnName  string `json:"property_column" yaml:"property_column"`
	ColumnType  string `json:"property_type" yaml:"property_type"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type PropertyBreakout struct {
	Property *PropertyRef `json:"property" yaml:"property"`
	Values   []string     `json:"values" yaml:"values"`
}

type Metric struct {
	// A pointer preserves [] (clear) separately from omission (leave unchanged).
	PropertyBreakouts           *[]PropertyBreakout          `json:"property_breakouts,omitempty" yaml:"property_breakouts,omitempty"`
	SyncID                      string                       `json:"sync_id" yaml:"sync_id"`
	ExistingID                  string                       `json:"existing_id,omitempty" yaml:"existing_id,omitempty"`
	UpgradeByName               bool                         `json:"upgrade_by_name,omitempty" yaml:"upgrade_by_name,omitempty"`
	Name                        string                       `json:"name" yaml:"name"`
	Description                 string                       `json:"description,omitempty" yaml:"description,omitempty"`
	MetricType                  string                       `json:"metric_type" yaml:"metric_type"`
	FormatAsPercent             bool                         `json:"format_as_percent,omitempty" yaml:"format_as_percent,omitempty"`
	ReferenceURL                string                       `json:"reference_url,omitempty" yaml:"reference_url,omitempty"`
	DesiredChange               string                       `json:"desired_change,omitempty" yaml:"desired_change,omitempty"`
	SimpleMetricAggregation     *SimpleMetricAggregation     `json:"simple_metric_aggregation,omitempty" yaml:"simple_metric_aggregation,omitempty"`
	RatioMetricAggregation      *RatioMetricAggregation      `json:"ratio_metric_aggregation,omitempty" yaml:"ratio_metric_aggregation,omitempty"`
	PercentileMetricAggregation *PercentileMetricAggregation `json:"percentile_metric_aggregation,omitempty" yaml:"percentile_metric_aggregation,omitempty"`
	GuardrailCutoffThreshold    *float64                     `json:"guardrail_cutoff_threshold,omitempty" yaml:"guardrail_cutoff_threshold,omitempty"`
}

type SimpleMetricAggregation struct {
	Operation             string          `json:"operation" yaml:"operation"`
	Measure               MeasureRef      `json:"measure" yaml:"measure"`
	TimeframeStartValue   *float64        `json:"timeframe_start_value,omitempty" yaml:"timeframe_start_value,omitempty"`
	TimeframeEndValue     *float64        `json:"timeframe_end_value,omitempty" yaml:"timeframe_end_value,omitempty"`
	TimeframeUnit         string          `json:"timeframe_unit,omitempty" yaml:"timeframe_unit,omitempty"`
	PropertyFilters       PropertyFilters `json:"property_filters,omitempty" yaml:"property_filters,omitempty"`
	WinsorLowerPercentile *float64        `json:"winsor_lower_percentile,omitempty" yaml:"winsor_lower_percentile,omitempty"`
	WinsorUpperPercentile *float64        `json:"winsor_upper_percentile,omitempty" yaml:"winsor_upper_percentile,omitempty"`
	WinsorLowerFixedValue *float64        `json:"winsor_lower_fixed_value,omitempty" yaml:"winsor_lower_fixed_value,omitempty"`
	WinsorUpperFixedValue *float64        `json:"winsor_upper_fixed_value,omitempty" yaml:"winsor_upper_fixed_value,omitempty"`
	WinsorizationStrategy *string         `json:"winsorization_strategy,omitempty" yaml:"winsorization_strategy,omitempty"`
	// Without aging_threshold_days, the aging cutoff is timeframe_end_value in timeframe_unit.
	AgingThresholdDays       *Integer `json:"aging_threshold_days,omitempty" yaml:"aging_threshold_days,omitempty"`
	EnableAgingSubjectFilter *bool    `json:"enable_aging_subject_filter,omitempty" yaml:"enable_aging_subject_filter,omitempty"`
	// Threshold aggregation fields. Type, comparison operator, and breach value are
	// required when operation is "threshold"; timeframe fields are optional as a pair.
	ThresholdAggregationType    string   `json:"threshold_aggregation_type,omitempty" yaml:"threshold_aggregation_type,omitempty"`
	ThresholdComparisonOperator string   `json:"threshold_comparison_operator,omitempty" yaml:"threshold_comparison_operator,omitempty"`
	ThresholdBreachValue        *float64 `json:"threshold_breach_value,omitempty" yaml:"threshold_breach_value,omitempty"`
	ThresholdTimeframeValue     *float64 `json:"threshold_timeframe_value,omitempty" yaml:"threshold_timeframe_value,omitempty"`
	ThresholdTimeframeDimension string   `json:"threshold_timeframe_dimension,omitempty" yaml:"threshold_timeframe_dimension,omitempty"`
}

type RatioMetricAggregation struct {
	NumeratorAggregation   SimpleMetricAggregation `json:"numerator_aggregation" yaml:"numerator_aggregation"`
	DenominatorAggregation SimpleMetricAggregation `json:"denominator_aggregation" yaml:"denominator_aggregation"`
}

type PercentileMetricAggregation struct {
	PropertyFilters PropertyFilters `json:"property_filters,omitempty" yaml:"property_filters,omitempty"`
	Measure         MeasureRef      `json:"measure" yaml:"measure"`
	Percentile      float64         `json:"percentile" yaml:"percentile"`
}

type MeasureRef struct {
	Kind                         string `json:"kind,omitempty" yaml:"kind,omitempty"`
	MeasureSyncID                string `json:"measure_sync_id,omitempty" yaml:"measure_sync_id,omitempty"`
	WarehouseMetricSourceSyncID  string `json:"warehouse_metric_source_sync_id,omitempty" yaml:"warehouse_metric_source_sync_id,omitempty"`
	WarehouseMetricSourceSyncTag string `json:"warehouse_metric_source_sync_tag,omitempty" yaml:"warehouse_metric_source_sync_tag,omitempty"`
	WarehouseMetricMeasureID     string `json:"warehouse_metric_measure_id,omitempty" yaml:"warehouse_metric_measure_id,omitempty"`
	SubjectTypeName              string `json:"subject_type_name,omitempty" yaml:"subject_type_name,omitempty"`
}

type PropertyFilter struct {
	Property  *PropertyRef `json:"property,omitempty" yaml:"property,omitempty"`
	Measure   *MeasureRef  `json:"measure,omitempty" yaml:"measure,omitempty"`
	Operation string       `json:"operation" yaml:"operation"`
	Values    []string     `json:"values" yaml:"values"`
}

type PropertyRef struct {
	PropertySyncID               string `json:"property_sync_id,omitempty" yaml:"property_sync_id,omitempty"`
	WarehouseMetricSourceSyncID  string `json:"warehouse_metric_source_sync_id,omitempty" yaml:"warehouse_metric_source_sync_id,omitempty"`
	WarehouseMetricSourceSyncTag string `json:"warehouse_metric_source_sync_tag,omitempty" yaml:"warehouse_metric_source_sync_tag,omitempty"`
	WarehouseMetricPropertyID    string `json:"warehouse_metric_property_id,omitempty" yaml:"warehouse_metric_property_id,omitempty"`
}

type MetricCollection struct {
	SyncID        string                   `json:"sync_id" yaml:"sync_id"`
	ExistingID    string                   `json:"existing_id,omitempty" yaml:"existing_id,omitempty"`
	UpgradeByName bool                     `json:"upgrade_by_name,omitempty" yaml:"upgrade_by_name,omitempty"`
	Name          string                   `json:"name" yaml:"name"`
	Description   string                   `json:"description,omitempty" yaml:"description,omitempty"`
	IsGuardrail   bool                     `json:"is_guardrail" yaml:"is_guardrail,omitempty"`
	Metrics       []MetricCollectionMember `json:"metrics" yaml:"metrics,omitempty"`
}

type MetricCollectionMember struct {
	MetricSyncTag string `json:"metric_sync_tag,omitempty" yaml:"metric_sync_tag,omitempty"`
	MetricSyncID  string `json:"metric_sync_id" yaml:"metric_sync_id"`
	// ExistingID is parsed only so validation can explain that members must be synced metrics.
	ExistingID string `json:"existing_id,omitempty" yaml:"existing_id,omitempty"`
}

type FileConfig struct {
	Path   string
	Config SyncConfig
}

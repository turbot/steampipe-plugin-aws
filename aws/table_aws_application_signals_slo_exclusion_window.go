package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/applicationsignals"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func tableAwsApplicationSignalsSloExclusionWindow(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "aws_application_signals_slo_exclusion_window",
		Description: "AWS CloudWatch Application Signals Service Level Objective Exclusion Window",
		List: &plugin.ListConfig{
			KeyColumns: plugin.SingleColumn("slo_arn"),
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: shouldIgnoreErrors([]string{"ResourceNotFoundException"}),
			},
			Hydrate: listApplicationSignalsSloExclusionWindows,
			Tags:    map[string]string{"service": "application-signals", "action": "ListServiceLevelObjectiveExclusionWindows"},
		},
		GetMatrixItemFunc: SupportedRegionMatrix(AWS_APPLICATION_SIGNALS_SERVICE_ID),
		Columns: awsRegionalColumns([]*plugin.Column{
			{
				Name:        "slo_arn",
				Description: "The ARN of the SLO this exclusion window belongs to.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromQual("slo_arn"),
			},
			{
				Name:        "reason",
				Description: "The explanation for why this time period should be excluded from SLO calculations.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "recurrence_rule",
				Description: "The recurrence rule for the exclusion window.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "start_time",
				Description: "The start of the SLO time window exclusion.",
				Type:        proto.ColumnType_TIMESTAMP,
			},
			{
				Name:        "window",
				Description: "The exclusion window duration configuration.",
				Type:        proto.ColumnType_JSON,
			},
		}),
	}
}

//// LIST FUNCTION

func listApplicationSignalsSloExclusionWindows(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	sloArn := d.EqualsQualString("slo_arn")
	if sloArn == "" {
		return nil, nil
	}

	svc, err := ApplicationSignalsClient(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_application_signals_slo_exclusion_window.listApplicationSignalsSloExclusionWindows", "client_error", err)
		return nil, err
	}

	input := &applicationsignals.ListServiceLevelObjectiveExclusionWindowsInput{Id: aws.String(sloArn)}

	maxLimit := int32(10)
	if d.QueryContext.Limit != nil {
		limit := int32(*d.QueryContext.Limit)
		if limit < maxLimit {
			if limit < 1 {
				maxLimit = 1
			} else {
				maxLimit = limit
			}
		}
	}
	input.MaxResults = aws.Int32(maxLimit)

	paginator := applicationsignals.NewListServiceLevelObjectiveExclusionWindowsPaginator(
		svc,
		input,
		func(o *applicationsignals.ListServiceLevelObjectiveExclusionWindowsPaginatorOptions) {
			o.StopOnDuplicateToken = true
		},
	)

	for paginator.HasMorePages() {
		d.WaitForListRateLimit(ctx)

		output, err := paginator.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("aws_application_signals_slo_exclusion_window.listApplicationSignalsSloExclusionWindows", "api_error", err)
			return nil, err
		}

		for _, exclusionWindow := range output.ExclusionWindows {
			d.StreamListItem(ctx, exclusionWindow)

			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}

	return nil, nil
}

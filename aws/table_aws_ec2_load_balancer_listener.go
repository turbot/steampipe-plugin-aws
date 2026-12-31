package aws

import (
	"context"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/aws/smithy-go"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableAwsEc2ApplicationLoadBalancerListener(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "aws_ec2_load_balancer_listener",
		Description: "AWS EC2 Load Balancer Listener",
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("arn"),
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: shouldIgnoreErrors([]string{"ListenerNotFound", "LoadBalancerNotFound", "ValidationError"}),
			},
			Hydrate: getEc2LoadBalancerListener,
			Tags:    map[string]string{"service": "elasticloadbalancing", "action": "DescribeLoadBalancers"},
		},
		HydrateConfig: []plugin.HydrateConfig{
			{
				Func: getEc2LoadBalancerListenerAttributes,
				Tags: map[string]string{"service": "elasticloadbalancing", "action": "DescribeListenerAttributes"},
			},
		},
		List: &plugin.ListConfig{
			ParentHydrate: listEc2LoadBalancers,
			Hydrate:       listEc2LoadBalancerListeners,
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "load_balancer_arn", Require: plugin.Optional},
			},
			Tags: map[string]string{"service": "elasticloadbalancing", "action": "DescribeLoadBalancers"},
		},
		GetMatrixItemFunc: SupportedRegionMatrix(AWS_ELASTICLOADBALANCING_SERVICE_ID),
		Columns: awsRegionalColumns([]*plugin.Column{
			{
				Name:        "arn",
				Description: "The Amazon Resource Name (ARN) of the listener.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ListenerArn"),
			},
			{
				Name:        "load_balancer_arn",
				Description: "The Amazon Resource Name (ARN) of the load balancer.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "port",
				Description: "The port on which the load balancer is listening.",
				Type:        proto.ColumnType_INT,
			},
			{
				Name:        "protocol",
				Description: "The protocol for connections from clients to the load balancer.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "ssl_policy",
				Description: "The security policy that defines which protocols and ciphers are supported.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "alpn_policy",
				Description: "The name of the Application-Layer Protocol Negotiation (ALPN) policy.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "certificates",
				Description: "The default certificate for the listener.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "default_actions",
				Description: "The default actions for the listener.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "mutual_authentication",
				Description: "The mutual authentication configuration information.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "attributes",
				Description: "The listener attributes as a map of key to value, for example tcp.idle_timeout.seconds for Network Load Balancer TCP listeners and Gateway Load Balancer listeners.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getEc2LoadBalancerListenerAttributes,
				Transform:   transform.FromValue(),
			},

			// Standard columns
			{
				Name:        "title",
				Description: resourceInterfaceDescription("title"),
				Type:        proto.ColumnType_STRING,
				Transform:   transform.From(getEc2ApplicationLoadBalancerListenerTurbotTitle),
			},
			{
				Name:        "akas",
				Description: resourceInterfaceDescription("akas"),
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("ListenerArn").Transform(arnToAkas),
			},
		}),
	}
}

//// PARENT LIST FUNCTION

func listEc2LoadBalancers(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	// Create Session
	svc, err := ELBV2Client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.listEc2LoadBalancers", "connection_error", err)
		return nil, err
	}

	// Limiting the results
	maxLimit := int32(400)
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

	input := &elasticloadbalancingv2.DescribeLoadBalancersInput{
		PageSize: aws.Int32(maxLimit),
	}

	paginator := elasticloadbalancingv2.NewDescribeLoadBalancersPaginator(svc, input, func(o *elasticloadbalancingv2.DescribeLoadBalancersPaginatorOptions) {
		o.StopOnDuplicateToken = true
	})

	// List call
	for paginator.HasMorePages() {
		// apply rate limiting
		d.WaitForListRateLimit(ctx)

		output, err := paginator.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.listEc2LoadBalancers", "api_error", err)
			return nil, err
		}

		for _, items := range output.LoadBalancers {
			d.StreamListItem(ctx, items)
		}

	}

	return nil, err
}

//// LIST FUNCTION

func listEc2LoadBalancerListeners(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	loadBalancerArn := d.EqualsQualString("load_balancer_arn")
	// Get the details of load balancer
	loadBalancerDetails := h.Item.(types.LoadBalancer)

	// Minimize API call based on provided load balancer ARN
	if loadBalancerArn != "" && loadBalancerArn != *loadBalancerDetails.LoadBalancerArn {
		return nil, nil
	}

	// Create Session
	svc, err := ELBV2Client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.listEc2LoadBalancerListeners", "connection_error", err)
		return nil, err
	}

	// Limiting the results
	maxLimit := int32(400)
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

	input := &elasticloadbalancingv2.DescribeListenersInput{
		LoadBalancerArn: aws.String(string(*loadBalancerDetails.LoadBalancerArn)),
		PageSize:        aws.Int32(maxLimit),
	}

	paginator := elasticloadbalancingv2.NewDescribeListenersPaginator(svc, input, func(o *elasticloadbalancingv2.DescribeListenersPaginatorOptions) {
		o.StopOnDuplicateToken = true
	})

	// List call
	for paginator.HasMorePages() {
		// apply rate limiting
		d.WaitForListRateLimit(ctx)

		output, err := paginator.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.listEc2LoadBalancerListeners", "api_error", err)
			return nil, err
		}

		for _, items := range output.Listeners {
			d.StreamListItem(ctx, items)

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

	}

	return nil, err
}

//// HYDRATE FUNCTIONS

func getEc2LoadBalancerListener(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	listenerArn := d.EqualsQuals["arn"].GetStringValue()

	// Create service
	svc, err := ELBV2Client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.getEc2LoadBalancerListener", "connection_error", err)
		return nil, err
	}

	params := &elasticloadbalancingv2.DescribeListenersInput{
		ListenerArns: []string{listenerArn},
	}

	op, err := svc.DescribeListeners(ctx, params)
	if err != nil {
		return nil, err
	}

	if len(op.Listeners) > 0 {
		return op.Listeners[0], nil
	}
	return nil, nil
}

func getEc2LoadBalancerListenerAttributes(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	listener := h.Item.(types.Listener)

	// Create service
	svc, err := ELBV2Client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.getEc2LoadBalancerListenerAttributes", "connection_error", err)
		return nil, err
	}

	op, err := svc.DescribeListenerAttributes(ctx, &elasticloadbalancingv2.DescribeListenerAttributesInput{
		ListenerArn: listener.ListenerArn,
	})
	if err != nil {
		// The listener was deleted after it was listed. Skip the column for this row instead of failing the query.
		var ae smithy.APIError
		if errors.As(err, &ae) && ae.ErrorCode() == "ListenerNotFound" {
			return nil, nil
		}
		plugin.Logger(ctx).Error("aws_ec2_load_balancer_listener.getEc2LoadBalancerListenerAttributes", "api_error", err)
		return nil, err
	}

	return listenerAttributesMap(op.Attributes), nil
}

// listenerAttributesMap turns the attribute list into a key to value map. Attributes without a key are skipped.
func listenerAttributesMap(attrs []types.ListenerAttribute) map[string]string {
	out := make(map[string]string, len(attrs))
	for _, a := range attrs {
		if a.Key == nil {
			continue
		}
		v := ""
		if a.Value != nil {
			v = *a.Value
		}
		out[*a.Key] = v
	}
	return out
}

//// TRANSFORM FUNCTIONS ////

func getEc2ApplicationLoadBalancerListenerTurbotTitle(_ context.Context, d *transform.TransformData) (interface{}, error) {
	data := d.HydrateItem.(types.Listener)
	splitID := strings.Split(string(*data.ListenerArn), "/")
	title := splitID[2] + "-" + splitID[4]
	return title, nil
}

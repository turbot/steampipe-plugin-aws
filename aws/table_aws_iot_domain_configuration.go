package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iot"
	"github.com/aws/aws-sdk-go-v2/service/iot/types"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableAwsIoTDomainConfiguration(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "aws_iot_domain_configuration",
		Description: "AWS IoT Domain Configuration",
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("domain_configuration_name"),
			Hydrate:    getIoTDomainConfiguration,
			Tags:       map[string]string{"service": "iot", "action": "DescribeDomainConfiguration"},
			IgnoreConfig: &plugin.IgnoreConfig{
				ShouldIgnoreErrorFunc: shouldIgnoreErrors([]string{"ResourceNotFoundException", "InvalidRequestException"}),
			},
		},
		List: &plugin.ListConfig{
			Hydrate: listIoTDomainConfigurations,
			Tags:    map[string]string{"service": "iot", "action": "ListDomainConfigurations"},
			KeyColumns: []*plugin.KeyColumn{
				{
					Name:    "service_type",
					Require: plugin.Optional,
				},
			},
		},
		HydrateConfig: []plugin.HydrateConfig{
			{
				Func: getIoTDomainConfiguration,
				Tags: map[string]string{"service": "iot", "action": "DescribeDomainConfiguration"},
			},
			{
				Func: getIoTDomainConfigurationTags,
				Tags: map[string]string{"service": "iot", "action": "ListTagsForResource"},
			},
		},
		GetMatrixItemFunc: SupportedRegionMatrix(AWS_IOT_SERVICE_ID),
		Columns: awsRegionalColumns([]*plugin.Column{
			{
				Name:        "domain_configuration_name",
				Description: "The name of the domain configuration.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "arn",
				Description: "The ARN of the domain configuration.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("DomainConfigurationArn"),
			},
			{
				Name:        "service_type",
				Description: "The type of service delivered by the endpoint: DATA, CREDENTIAL_PROVIDER or JOBS.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "domain_name",
				Description: "The name of the domain.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "domain_type",
				Description: "The type of the domain: ENDPOINT, AWS_MANAGED or CUSTOMER_MANAGED.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "domain_configuration_status",
				Description: "The status of the domain configuration: ENABLED or DISABLED.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "application_protocol",
				Description: "The application protocol of the domain configuration: SECURE_MQTT, MQTT_WSS, HTTPS or DEFAULT.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "authentication_type",
				Description: "The authentication type of the domain configuration: CUSTOM_AUTH_X509, CUSTOM_AUTH, AWS_X509, AWS_SIGV4 or DEFAULT.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "last_status_change_date",
				Description: "The date and time the domain configuration's status was last changed.",
				Type:        proto.ColumnType_TIMESTAMP,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "tls_security_policy",
				Description: "The TLS security policy of the domain configuration, for example IoTSecurityPolicy_TLS13_1_2_2022_10.",
				Type:        proto.ColumnType_STRING,
				Hydrate:     getIoTDomainConfiguration,
				Transform:   transform.FromField("TlsConfig.SecurityPolicy"),
			},
			{
				Name:        "tls_config",
				Description: "An object that specifies the TLS configuration for the domain, including its security policy.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "server_certificates",
				Description: "A list of the server certificates of the domain configuration and their status.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "server_certificate_config",
				Description: "The server certificate configuration, including OCSP stapling settings.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "client_certificate_config",
				Description: "The client certificate configuration, including the ARN of the client certificate callback Lambda function.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "authorizer_config",
				Description: "An object that specifies the authorization service for the domain.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfiguration,
			},
			{
				Name:        "tags_src",
				Description: "A list of tags attached to the domain configuration.",
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfigurationTags,
				Transform:   transform.FromField("Tags"),
			},

			// Steampipe standard columns
			{
				Name:        "title",
				Description: resourceInterfaceDescription("title"),
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("DomainConfigurationName"),
			},
			{
				Name:        "tags",
				Description: resourceInterfaceDescription("tags"),
				Type:        proto.ColumnType_JSON,
				Hydrate:     getIoTDomainConfigurationTags,
				Transform:   transform.From(iotDomainConfigurationTagListToTagsMap),
			},
			{
				Name:        "akas",
				Description: resourceInterfaceDescription("akas"),
				Type:        proto.ColumnType_JSON,
				Transform:   transform.FromField("DomainConfigurationArn").Transform(transform.EnsureStringArray),
			},
		}),
	}
}

//// LIST FUNCTION

func listIoTDomainConfigurations(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	// Create Session
	svc, err := IoTClient(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_iot_domain_configuration.listIoTDomainConfigurations", "connection_error", err)
		return nil, err
	}
	if svc == nil {
		// Unsupported region, return no data
		return nil, nil
	}

	// Limiting the results
	maxLimit := int32(250)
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

	input := &iot.ListDomainConfigurationsInput{
		PageSize: aws.Int32(maxLimit),
	}
	if serviceType := d.EqualsQualString("service_type"); serviceType != "" {
		input.ServiceType = types.ServiceType(serviceType)
	}

	paginator := iot.NewListDomainConfigurationsPaginator(svc, input, func(o *iot.ListDomainConfigurationsPaginatorOptions) {
		o.Limit = maxLimit
		o.StopOnDuplicateToken = true
	})

	// List call
	for paginator.HasMorePages() {
		// apply rate limiting
		d.WaitForListRateLimit(ctx)

		output, err := paginator.NextPage(ctx)
		if err != nil {
			plugin.Logger(ctx).Error("aws_iot_domain_configuration.listIoTDomainConfigurations", "api_error", err)
			return nil, err
		}

		for _, item := range output.DomainConfigurations {
			d.StreamListItem(ctx, item)

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getIoTDomainConfiguration(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	name := ""
	if h.Item != nil {
		if item, ok := h.Item.(types.DomainConfigurationSummary); ok && item.DomainConfigurationName != nil {
			name = *item.DomainConfigurationName
		}
	} else {
		name = d.EqualsQualString("domain_configuration_name")
	}

	if name == "" {
		return nil, nil
	}

	// Create service
	svc, err := IoTClient(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_iot_domain_configuration.getIoTDomainConfiguration", "connection_error", err)
		return nil, err
	}
	if svc == nil {
		// Unsupported region, return no data
		return nil, nil
	}

	params := &iot.DescribeDomainConfigurationInput{
		DomainConfigurationName: aws.String(name),
	}

	resp, err := svc.DescribeDomainConfiguration(ctx, params)
	if err != nil {
		plugin.Logger(ctx).Error("aws_iot_domain_configuration.getIoTDomainConfiguration", "api_error", err)
		return nil, err
	}

	return resp, nil
}

func getIoTDomainConfigurationTags(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	arn := ""
	switch item := h.Item.(type) {
	case *iot.DescribeDomainConfigurationOutput:
		arn = aws.ToString(item.DomainConfigurationArn)
	case types.DomainConfigurationSummary:
		arn = aws.ToString(item.DomainConfigurationArn)
	}

	if arn == "" {
		return nil, nil
	}

	// Create service
	svc, err := IoTClient(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("aws_iot_domain_configuration.getIoTDomainConfigurationTags", "connection_error", err)
		return nil, err
	}
	if svc == nil {
		// Unsupported region, return no data
		return nil, nil
	}

	params := &iot.ListTagsForResourceInput{
		ResourceArn: aws.String(arn),
	}

	tags, err := svc.ListTagsForResource(ctx, params)
	if err != nil {
		plugin.Logger(ctx).Error("aws_iot_domain_configuration.getIoTDomainConfigurationTags", "api_error", err)
		return nil, err
	}

	return tags, nil
}

//// TRANSFORM FUNCTIONS

func iotDomainConfigurationTagListToTagsMap(_ context.Context, d *transform.TransformData) (interface{}, error) {
	data, ok := d.HydrateItem.(*iot.ListTagsForResourceOutput)
	if !ok || data == nil || len(data.Tags) == 0 {
		return nil, nil
	}

	tags := map[string]string{}
	for _, tag := range data.Tags {
		tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}
	return tags, nil
}

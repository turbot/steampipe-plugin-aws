---
title: "Steampipe Table: aws_iot_domain_configuration - Query AWS IoT Domain Configurations using SQL"
description: "Allows users to query AWS IoT Core domain configurations, including their endpoints, TLS security policies, server certificates and authentication settings."
folder: "IoT Core"
---

# Table: aws_iot_domain_configuration - Query AWS IoT Domain Configurations using SQL

An AWS IoT Core domain configuration sets how devices connect to an IoT endpoint: the domain name, the server certificates, the authentication type, the application protocol and the TLS security policy. Each account has default domain configurations such as `iot:Data-ATS` and `iot:CredentialProvider`, and you can add your own for custom or AWS-managed domains.

## Table Usage Guide

The `aws_iot_domain_configuration` table in Steampipe lists the domain configurations in each region, both the defaults and the ones you create. Use it to check the TLS security policy of each device endpoint, to find custom domains and their certificates, and to review authentication and protocol settings.

## Examples

### Basic info
List each domain configuration with its endpoint, type and status.

```sql+postgres
select
  domain_configuration_name,
  domain_name,
  domain_type,
  service_type,
  domain_configuration_status,
  region
from
  aws_iot_domain_configuration;
```

```sql+sqlite
select
  domain_configuration_name,
  domain_name,
  domain_type,
  service_type,
  domain_configuration_status,
  region
from
  aws_iot_domain_configuration;
```

### List the TLS security policy of each data endpoint
Check the TLS floor of device endpoints. Policies whose names start with `IoTSecurityPolicy_TLS13_1_3` accept only TLS 1.3, which hybrid post-quantum key exchange needs. Policies such as `IoTSecurityPolicy_TLS12_1_0_2015_01` still accept TLS 1.0 and 1.1.

```sql+postgres
select
  domain_configuration_name,
  domain_name,
  tls_security_policy,
  region
from
  aws_iot_domain_configuration
where
  service_type = 'DATA';
```

```sql+sqlite
select
  domain_configuration_name,
  domain_name,
  tls_security_policy,
  region
from
  aws_iot_domain_configuration
where
  service_type = 'DATA';
```

### List enabled domain configurations that still accept TLS 1.0 or 1.1
Find device endpoints whose security policy allows TLS versions older than 1.2.

```sql+postgres
select
  domain_configuration_name,
  domain_name,
  tls_config ->> 'SecurityPolicy' as security_policy,
  region
from
  aws_iot_domain_configuration
where
  domain_configuration_status = 'ENABLED'
  and tls_config ->> 'SecurityPolicy' like '%TLS12_1_0%';
```

```sql+sqlite
select
  domain_configuration_name,
  domain_name,
  json_extract(tls_config, '$.SecurityPolicy') as security_policy,
  region
from
  aws_iot_domain_configuration
where
  domain_configuration_status = 'ENABLED'
  and json_extract(tls_config, '$.SecurityPolicy') like '%TLS12_1_0%';
```

### Get the server certificates of custom domain configurations
Review the certificates and their status for domain configurations that use your own domain name.

```sql+postgres
select
  domain_configuration_name,
  domain_name,
  cert ->> 'ServerCertificateArn' as certificate_arn,
  cert ->> 'ServerCertificateStatus' as certificate_status
from
  aws_iot_domain_configuration,
  jsonb_array_elements(server_certificates) as cert
where
  domain_type = 'CUSTOMER_MANAGED';
```

```sql+sqlite
select
  domain_configuration_name,
  domain_name,
  json_extract(cert.value, '$.ServerCertificateArn') as certificate_arn,
  json_extract(cert.value, '$.ServerCertificateStatus') as certificate_status
from
  aws_iot_domain_configuration,
  json_each(server_certificates) as cert
where
  domain_type = 'CUSTOMER_MANAGED';
```

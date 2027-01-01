---
title: "Steampipe Table: aws_application_signals_slo_exclusion_window - Query AWS CloudWatch Application Signals SLO Exclusion Windows using SQL"
description: "Allows users to query AWS CloudWatch Application Signals SLO Exclusion Windows for information about time periods excluded from SLO calculations."
folder: "Application Signals"
---

# Table: aws_application_signals_slo_exclusion_window - Query AWS CloudWatch Application Signals SLO Exclusion Windows using SQL

The AWS CloudWatch Application Signals SLO Exclusion Window allows you to define time periods that should be excluded from service level objective calculations, such as planned maintenance windows or known outage periods.

## Table Usage Guide

The `aws_application_signals_slo_exclusion_window` table in Steampipe provides you with information about exclusion windows configured for CloudWatch Application Signals service level objectives. This table allows you, as a DevOps engineer, to query exclusion window details, including their duration, recurrence rules, and reasons. You can utilize this table to audit which SLOs have maintenance windows configured and understand their schedules. The schema outlines the various attributes of the exclusion window for you, including the window duration, start time, and recurrence expression.

## Examples

### Basic info
Explore the exclusion windows configured for your service level objectives, including why they exist and when they apply. This helps you confirm which periods are excluded from SLO calculations.

```sql+postgres
select
  slo_arn,
  reason,
  start_time,
  "window"
from
  aws_application_signals_slo_exclusion_window;
```

```sql+sqlite
select
  slo_arn,
  reason,
  start_time,
  "window"
from
  aws_application_signals_slo_exclusion_window;
```

### List recurring exclusion windows
Identify exclusion windows that have a recurrence rule configured, indicating scheduled maintenance periods.

```sql+postgres
select
  slo_arn,
  reason,
  recurrence_rule,
  "window"
from
  aws_application_signals_slo_exclusion_window
where
  recurrence_rule ->> 'Expression' is not null;
```

```sql+sqlite
select
  slo_arn,
  reason,
  recurrence_rule,
  "window"
from
  aws_application_signals_slo_exclusion_window
where
  json_extract(recurrence_rule, '$.Expression') is not null;
```

### List exclusion windows for a specific SLO
Query exclusion windows for a specific service level objective of interest.

```sql+postgres
select
  slo_arn,
  reason,
  start_time,
  "window"
from
  aws_application_signals_slo_exclusion_window
where
  slo_arn = 'arn:aws:application-signals:us-east-1:123456789012:slo/my-slo';
```

```sql+sqlite
select
  slo_arn,
  reason,
  start_time,
  "window"
from
  aws_application_signals_slo_exclusion_window
where
  slo_arn = 'arn:aws:application-signals:us-east-1:123456789012:slo/my-slo';
```

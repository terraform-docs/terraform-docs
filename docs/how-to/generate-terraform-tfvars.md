---
title: "Generate terraform.tfvars"
description: "How to generate terraform.tfvars file with terraform-docs"
menu:
  docs:
    parent: "how-to"
weight: 208
toc: false
---

Since `v0.9.0`

You can generate `terraform.tfvars` in both `hcl` and `json` format by executing
the following, respectively:

```bash
terraform-docs tfvars hcl /path/to/module

terraform-docs tfvars json /path/to/module
```

{{< alert type="info" >}}
Required input variables will be `""` (empty) in HCL and `null` in JSON format.
{{< /alert >}}

## Write a standalone variable file

By default, `--output-file` inserts HTML comments around the generated
content. Terraform cannot parse these markers in a variable file. Use
`--output-mode replace` with a content-only template to omit them.

Run either command from the module directory. Choose a separate output
file because replace mode overwrites the entire file on each run.

```bash
terraform-docs tfvars hcl --output-file generated.tfvars \
  --output-mode replace --output-template '{{ .Content }}' .

terraform-docs tfvars json --output-file generated.tfvars.json \
  --output-mode replace --output-template '{{ .Content }}' .
```

Fill in the required values before passing the file to Terraform with
`-var-file`. Keep your edits in a separate copy if you regenerate the file.

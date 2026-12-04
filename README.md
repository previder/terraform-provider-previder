# Previder Provider

The Previder provider is used to interact with resources in the Previder IaaS environment.
The provider needs to be configured with an API token that is provided by Previder.

## Important notice

This Terraform/OpenTofu provider is provided to you "as-is" and without warranty of any kind, express, implied or otherwise, including without limitation, any warranty of fitness for a particular purpose.

If you have any questions, we encourage you to do your own research, seek out experts, and discuss with your community.
If there are questions that remain unanswered, please send an e-mail to managed@previder.nl. We're going to do our best to help answer the questions that you have. Since the Terraform/OpenTofu provider is provided for free, please understand that more complex questions can only be answered for a fee.

## Documentation

The documentation for the provider and all resources is published on the
[Terraform Registry](https://registry.terraform.io/providers/previder/previder/latest/docs)
and can also be read in the [`docs/`](docs/) directory of this repository.

## Developing the provider

The documentation in `docs/` is generated with
[tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs). Do not edit it by hand.
It is built from:

- the schema descriptions (`MarkdownDescription`) in `internal/`
- the example configurations in `examples/`
- the templates in `templates/`

After changing one of these, regenerate the documentation. This requires Go and
Terraform; `tfplugindocs` is a Go tool dependency in `go.mod`, so no separate
installation is needed.

```shell
# Format the examples and regenerate docs/ (runs the go:generate directives in main.go)
go generate ./...

# Or run the steps separately
terraform fmt -recursive ./examples/
go tool tfplugindocs generate --provider-name previder

# Check that docs/ is valid for the Terraform Registry
go tool tfplugindocs validate --provider-name previder

# Check that the committed docs are up to date (this is what CI does)
go generate ./... && git diff --exit-code -- docs examples
```

To preview how a page renders on the Terraform Registry, paste it into the
[Doc Preview Tool](https://registry.terraform.io/tools/doc-preview).

The `docs` GitHub workflow regenerates the documentation on pushes to feature
branches and checks that it is up to date on pull requests.

## API Reference

This project uses the API client from the [previder-go-sdk](https://github.com/previder/previder-go-sdk) project.

## Contributing

* Check out the latest master to make sure the feature has not been implemented or the bug is not fixed yet
* Fork the project
* Start a feature/bugfix branch
* Commit and push until you are happy with your contribution
* Send a pull request describing your exact problem, what and how you fixed it

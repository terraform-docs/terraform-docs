output "present" {
  description = "An output that has an entry in the output values file."
  value       = "foo"
}

output "missing" {
  description = "An output with no entry in the output values file (terraform output -json omits null outputs)."
  value       = null
}

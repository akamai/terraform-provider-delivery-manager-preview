output "rules" {
  value = [
    {
      name = "Custom rule"
      behaviors = [
        {
          name = "origin",
          options = {
            hostname = "origin.example.com"
          }
        },
        {
          name = "cpCode",
          options = {
            value = {
              id = 7248
            }
          }
        },
        {
          name = "caching"
          options = {
            behavior = "MAX_AGE"
            ttl      = "6s"
          }
        }
      ]
      children = []
    }
  ]
}

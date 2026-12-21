resource "dynatrace_hub_extension_v2_config" "custom" {  
  name = "custom:mysql-extension"
  scope = "kubernetes"
  value = jsonencode(
    {
      "enabled": true,
      "description": "Test 2",
      "version": "0.0.2",
      "activationContext": "CONTAINER",
      "primaryFields": [],
      "primaryTags": [],
      "clusterNamePatterns": [],
      "executorId": "test",
      "sqlMySqlContainer": {
        "endpoints": [
          {
            "configType": "explicit",
            "host": "localhost",
            "authentication": {
              "scheme": "file",
              "authFile": "./credentials.txt"
            },
            "useConnectionString": false,
            "ssl": false,
            "primaryFields": [],
            "primaryTags": []
          }
        ]
      }
    }
  )
}

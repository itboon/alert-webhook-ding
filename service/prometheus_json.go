package service

func getPrometheusExampleJson() string {
	return `{
  "receiver": "team-alerts",
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "HighCPUUsage",
        "instance": "server01:9100",
        "job": "node",
        "severity": "warning",
        "service": "prometheus-operator-kube-state-metrics"
      },
      "annotations": {
        "description": "CPU usage is above 80% on server01",
        "summary": "High CPU usage detected"
      },
      "startsAt": "2024-10-30T10:01:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus.example.com/graph?g0.expr=100+-+%28avg+by%28instance%29+%28rate%28node_cpu_seconds_total%7Bmode%3D%22idle%22%7D%5B5m%5D%29%29+%2A+100%29+%3E+80",
      "fingerprint": "0123456789abcdef"
    }
  ],
  "groupLabels": {
    "alertname": "HighCPUUsage"
  },
  "commonLabels": {
    "alertname": "HighCPUUsage",
    "instance": "server01:9100",
    "job": "node",
    "severity": "warning"
  },
  "commonAnnotations": {
    "description": "CPU usage is above 80% on server01",
    "summary": "High CPU usage detected"
  },
  "externalURL": "http://alertmanager.example.com",
  "version": "4",
  "groupKey": "{}:{alertname=\"HighCPUUsage\"}"
}`
}

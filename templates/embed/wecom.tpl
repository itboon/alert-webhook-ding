{{- $statusIcon := "💔" }}
{{- if eq .status `resolved` }}{{ $statusIcon = "💚[RESOLVED]" }}{{ end }}
{{- $title := printf "%s %s" $statusIcon (index .alerts 0).labels.alertname }}
msgtype: "markdown"
markdown:
  content: |-
    {{- range $alert := .alerts }}
    {{ printf "%s [%s](%s)" $statusIcon $alert.labels.alertname $alert.generatorURL }}
    
    startsAt: <font color="comment">{{ $alert.startsAt }}</font>
    {{- if $alert.annotations.description }}
    description: <font color="comment">{{ $alert.annotations.description }}</font>
    {{- end }}
    
    Labels:
    {{- range $k, $v := $alert.labels }}
      {{ printf `> %s: <font color="comment">%s</font>` $k $v }}
    {{- end }}
    {{ end }}
    {{ printf "[Alertmanager](%s)" .externalURL }}
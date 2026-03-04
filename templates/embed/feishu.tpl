{{- $alertLens := (len .alerts) }}
{{- $statusIcon := printf "💔" }}
{{- $statusColor := printf "red" }}
  {{- if eq .status `resolved` }}
    {{- $statusIcon = printf "💚" }}
    {{- $statusColor = printf "green" }}
  {{- end }}
{{- $title := printf "%s [%s:%d] %s" $statusIcon (.status | upper) $alertLens (index .alerts 0).labels.alertname }}
msg_type: interactive
card:
  config:
    wide_screen_mode: true
  elements:
    - tag: div
      text:
        tag: lark_md
        content: |-
          {{- range $alert := .alerts }}
          {{ printf "%s [%s](%s)" $statusIcon $alert.labels.alertname $alert.generatorURL }}
          
          - startsAt: <font color='grey'>{{ $alert.startsAt }}</font>
          {{- if $alert.annotations.description }}
          - 告警内容: <font color='grey'>{{ $alert.annotations.description }}</font>
          {{- end }}
          
          Labels:
          {{- range $k, $v := $alert.labels }}
            {{ printf `- %s: <font color='grey'>%s</font>` $k $v }}
          {{- end }}
          
          ---
          {{ end }}
          {{ printf "[Alertmanager](%s)" .externalURL }}
  header:
    template: {{ if eq .status `resolved` }}green{{ else }}orange{{ end }}
    title:
      tag: plain_text
      content: |-
        {{ $title }}

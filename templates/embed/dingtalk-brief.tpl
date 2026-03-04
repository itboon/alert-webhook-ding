{{- $alertLens := (len .alerts) }}
{{- $statusIcon := printf "💔" }}
  {{- if eq .status `resolved` }}
    {{- $statusIcon = printf "💚" }}
  {{- end }}
{{- $title := printf "%s [%s:%d] %s" $statusIcon (.status | upper) $alertLens (index .alerts 0).labels.alertname }}
msgtype: markdown
markdown:
  title: |-
    {{ $title }}
  text: |-
    {{ printf "### %s\n" $title }}

    {{- with .commonLabels.clusterName }}
    **Cluster**: {{ . }}<br>
    {{- end }}

    {{- range $index, $alert := .alerts }}
    {{- $summary := $alert.labels.alertname }}
    {{- $statusColor := printf "red" }}
    {{- if $alert.annotations.summary }}{{ $summary = $alert.annotations.summary }}{{ end }}
    {{- if eq .status `resolved` }}{{ $statusColor = printf "green" }}{{ end }}
    {{ printf "**<font color='%s'>[%s:%d/%d]</font>** [%s](%s)" $statusColor .status (add $index 1) $alertLens $summary $alert.generatorURL }}

    **触发时间**: <font color='grey'>{{ $alert.startsAt | toDate "2006-01-02T15:04:05.000Z" | date "15:04:05 01-02" }}</font>
    {{- if $alert.annotations.description }}
    <br>**Description**: <font color='grey'>{{ $alert.annotations.description }}</font>
    {{- end }}

    ---
    {{ end }}
    {{ printf "[Alertmanager](%s)" .externalURL }}

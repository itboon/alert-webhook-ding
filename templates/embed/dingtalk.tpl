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
    {{ printf "### %s" $title }}

    {{- range $index, $alert := .alerts }}
    {{- $summary := $alert.labels.alertname }}
    {{- $statusColor := printf "red" }}
    {{- if $alert.annotations.summary }}{{ $summary = $alert.annotations.summary }}{{ end }}
    {{- if eq .status `resolved` }}{{ $statusColor = printf "green" }}{{ end }}
    {{ printf "**<font color='%s'>[%s:%d/%d]</font>** [%s](%s)" $statusColor .status (add $index 1) $alertLens $summary $alert.generatorURL }}

    **触发时间**: <font color='grey'>{{ $alert.startsAt }}</font>
    {{- if $alert.annotations.description }}
    <br>**Description**: <font color='grey'>{{ $alert.annotations.description }}</font>
    {{- end }}

    **Labels**:
    {{- $excludedKeys := list "alertname" }}
      {{- if $alert.annotations.webhookMessageExcludedLabelKeys }}
        {{- $excludedKeys = splitList "," $alert.annotations.webhookMessageExcludedLabelKeys }}
      {{- end }}
    {{- range $k, $v := $alert.labels }}
      {{- if not (has $k $excludedKeys) }}
      {{ printf `> - %s: <font color='grey'>%s</font>` $k $v }}
      {{- end }}
    {{- end }}

    ---
    {{ end }}
    {{ printf "[Alertmanager](%s)" .externalURL }}

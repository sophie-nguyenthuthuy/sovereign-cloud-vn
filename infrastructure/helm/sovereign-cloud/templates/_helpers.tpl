{{- define "scvn.fullname" -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "scvn.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
scvn.io/region: {{ .Values.global.region | quote }}
{{- end -}}

{{- define "scvn.assertVNRegion" -}}
{{- if .Values.global.residency.enforce -}}
{{- $allowed := list "vn-hn-1" "vn-hcm-1" "vn-dn-1" -}}
{{- if not (has .Values.global.region $allowed) -}}
{{- fail (printf "global.region %q is not a VN region — placement outside VN is prohibited by Decree 53/2022 Art. 26.2" .Values.global.region) -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Image reference for a map with repository and tag keys.
*/}}
{{- define "upcloud-csi-driver.image" -}}
{{- printf "%s:%s" .repository .tag -}}
{{- end -}}

{{/*
Driver image. An empty tag uses the chart's appVersion.
*/}}
{{- define "upcloud-csi-driver.driverImage" -}}
{{- include "upcloud-csi-driver.image" (dict "repository" .Values.image.repository "tag" (.Values.image.tag | default .Chart.AppVersion)) -}}
{{- end -}}

{{/*
Driver --log-level argument from a dict with the value's name and level.
*/}}
{{- define "upcloud-csi-driver.logLevelArg" -}}
{{- $levels := list "panic" "fatal" "error" "warn" "warning" "info" "debug" "trace" -}}
{{- $level := .level -}}
{{- if not (and (kindIs "string" $level) (has (lower $level) $levels)) -}}
{{- fail (printf "%s must be one of: %s" .name (join ", " $levels)) -}}
{{- end -}}
{{- printf "--log-level=%s" $level -}}
{{- end -}}

{{/*
klog --v argument of the sidecars and the snapshot controller.
*/}}
{{- define "upcloud-csi-driver.verbosityArg" -}}
{{- $verbosity := toString .Values.sidecarVerbosity -}}
{{- if not (regexMatch "^[0-9]+$" $verbosity) -}}
{{- fail "sidecarVerbosity must be a non-negative integer" -}}
{{- end -}}
{{- printf "--v=%s" $verbosity -}}
{{- end -}}

{{/*
StorageClasses from storageClasses.tiers and storageClasses.encryptedTiers, as a JSON list.
*/}}
{{- define "upcloud-csi-driver.storageClasses" -}}
{{- $known := list "maxiops" "hdd" "standard" -}}
{{- $classes := list -}}
{{- range $spec := list (list "tiers" "") (list "encryptedTiers" "-encrypted") -}}
{{- $key := index $spec 0 -}}
{{- $suffix := index $spec 1 -}}
{{- $tiers := index $.Values.storageClasses $key -}}
{{- if not (kindIs "slice" $tiers) -}}
{{- fail (printf "storageClasses.%s must be a list of tiers" $key) -}}
{{- end -}}
{{- range $tier := uniq $tiers -}}
{{- if not (has $tier $known) -}}
{{- fail (printf "storageClasses.%s: unknown tier %q; choose from: %s" $key (toString $tier) (join ", " $known)) -}}
{{- end -}}
{{- $class := dict "name" (printf "upcloud-block-storage-%s%s" $tier $suffix) "tier" $tier -}}
{{- if $suffix -}}
{{- $_ := set $class "encryption" "data-at-rest" -}}
{{- end -}}
{{- $classes = append $classes $class -}}
{{- end -}}
{{- end -}}
{{- toJson $classes -}}
{{- end -}}

{{/*
Zone shared by the controller and node plugins.
*/}}
{{- define "upcloud-csi-driver.zone" -}}
{{- $message := "zone is required: specify the UpCloud zone (e.g. fi-hel1)" -}}
{{- $zone := required $message .Values.zone -}}
{{- if not (kindIs "string" $zone) -}}
{{- fail "zone must be a string specifying the UpCloud zone (e.g. fi-hel1)" -}}
{{- end -}}
{{- if not (trim $zone) -}}
{{- fail $message -}}
{{- end -}}
{{- $zone -}}
{{- end -}}

{{/*
Labels used to identify chart-managed objects. Selectors keep the original app labels.
*/}}
{{- define "upcloud-csi-driver.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

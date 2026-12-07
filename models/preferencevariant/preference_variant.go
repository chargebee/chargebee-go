package preferencevariant

type PreferenceVariant struct {
	Value                    string `json:"value"`
	AllowOverrideInInterface bool   `json:"allow_override_in_interface"`
	AllowOverrideInApi       bool   `json:"allow_override_in_api"`
	Object                   string `json:"object"`
}

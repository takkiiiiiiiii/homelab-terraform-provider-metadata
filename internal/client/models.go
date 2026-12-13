package client

type Hypervisor struct {
	ID           ID      `json:"id" tfsdk:"id"`
	Name         string  `json:"name" tfsdk:"name"`
	ManagementIP string  `json:"management_ip" tfsdk:"management_ip"`
	Description  *string `json:"description" tfsdk:"description"`
}

type Network struct {
	ID          ID       `json:"id" tfsdk:"id"`
	Name        string   `json:"name" tfsdk:"name"`
	CIDR        string   `json:"cidr" tfsdk:"cidr"`
	Gateway     string   `json:"gateway" tfsdk:"gateway"`
	Nameservers []string `json:"nameservers" tfsdk:"nameservers"`
	DHCPStart   *string  `json:"dhcp_start" tfsdk:"dhcp_start"`
	DHCPEnd     *string  `json:"dhcp_end" tfsdk:"dhcp_end"`
	Description *string  `json:"description" tfsdk:"description"`
}

type IP struct {
	ID          ID      `json:"id" tfsdk:"id"`
	NetworkID   ID      `json:"network_id" tfsdk:"network_id"`
	InterfaceID *ID     `json:"interface_id" tfsdk:"interface_id"`
	IPAddress   string  `json:"ip_address" tfsdk:"ip_address"`
	Description *string `json:"description" tfsdk:"description"`
}

type SSHKey struct {
	ID        ID     `json:"id" tfsdk:"id"`
	Name      string `json:"name" tfsdk:"name"`
	PublicKey string `json:"public_key" tfsdk:"public_key"`
}

type NIC struct {
	Name        string   `json:"name" tfsdk:"name"`
	NetworkID   ID       `json:"network_id" tfsdk:"network_id"`
	MACAddress  string   `json:"mac_address" tfsdk:"mac_address"`
	IPAddresses []string `json:"ip_addresses" tfsdk:"ip_addresses"`
}

type Cloud struct {
	Username      string   `json:"username" tfsdk:"username"`
	Timezone      string   `json:"timezone" tfsdk:"timezone"`
	SSHPwauth     bool     `json:"ssh_pwauth" tfsdk:"ssh_pwauth"`
	DisableRoot   bool     `json:"disable_root" tfsdk:"disable_root"`
	SudoNopasswd  bool     `json:"sudo_nopasswd" tfsdk:"sudo_nopasswd"`
	PackageUpdate bool     `json:"package_update" tfsdk:"package_update"`
	Packages      []string `json:"packages" tfsdk:"packages"`
	VendorData    *string  `json:"vendor_data" tfsdk:"vendor_data"`
}

type Instance struct {
	ID string `json:"id" tfsdk:"id"`
	InstanceFields
}

type KeyInput struct {
	Name      string `json:"name" tfsdk:"name"`
	PublicKey string `json:"public_key" tfsdk:"public_key"`
}

type PutInstance struct {
	InstanceFields
	MetadataToken string `json:"metadata_token" tfsdk:"metadata_token"`
}

type InstanceFields struct {
	Hostname          string  `json:"hostname" tfsdk:"hostname"`
	HypervisorID      ID      `json:"hypervisor_id" tfsdk:"hypervisor_id"`
	Role              string  `json:"role" tfsdk:"role"`
	Environment       string  `json:"environment" tfsdk:"environment"`
	Description       *string `json:"description" tfsdk:"description"`
	NetworkInterfaces []NIC   `json:"network_interfaces" tfsdk:"network_interfaces"`
	SSHKeyIDs         []ID    `json:"ssh_key_ids" tfsdk:"ssh_key_ids"`
	CloudConfig       Cloud   `json:"cloud_config" tfsdk:"cloud_config"`
}

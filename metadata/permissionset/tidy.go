package permissionset

import (
	"sort"

	. "github.com/ForceCLI/force-md/general"
)

func (p *PermissionSet) Tidy() {
	p.ApplicationVisibilities.Tidy()
	p.ClassAccesses.Tidy()
	p.CustomPermissions.Tidy()
	p.CustomMetadataTypeAccesses.Tidy()
	p.FieldPermissions.Tidy()
	p.ObjectPermissions.Tidy()
	p.PageAccesses.Tidy()
	p.RecordTypeVisibilities.Tidy()
	p.TabSettings.Tidy()
	p.UserPermissions.Tidy()
	p.ExternalCredentialPrincipalAccesses.Tidy()
	p.ExternalDataSourceAccesses.Tidy()
	p.AgentAccesses.Tidy()
	p.EmailRoutingAddressAccesses.Tidy()
	p.GenComputingSummaryDefAccesses.Tidy()
	p.ServicePresenceStatusAccesses.Tidy()
	p.DataspaceScopes.Tidy()
}

func (op ObjectPermissionsList) Tidy() {
	sort.Slice(op, func(i, j int) bool {
		return op[i].Object < op[j].Object
	})
}

func (av *ApplicationVisibilityList) Tidy() {
	if len(*av) == 0 {
		return
	}
	sort.Slice(*av, func(i, j int) bool {
		return (*av)[i].Application < (*av)[j].Application
	})
	RemoveDuplicates(av)
}

func (ca ApexClassList) Tidy() {
	sort.Slice(ca, func(i, j int) bool {
		return ca[i].ApexClass < ca[j].ApexClass
	})
}

func (pa PageAccessList) Tidy() {
	sort.Slice(pa, func(i, j int) bool {
		return pa[i].ApexPage < pa[j].ApexPage
	})
}

func (ts TabSettingsList) Tidy() {
	sort.Slice(ts, func(i, j int) bool {
		return ts[i].Tab < ts[j].Tab
	})
}

func (rt RecordTypeVisibilityList) Tidy() {
	sort.Slice(rt, func(i, j int) bool {
		return rt[i].RecordType < rt[j].RecordType
	})
}

func (cp CustomPermissionList) Tidy() {
	sort.Slice(cp, func(i, j int) bool {
		return cp[i].Name < cp[j].Name
	})
}

func (cp CustomMetadataTypeList) Tidy() {
	sort.Slice(cp, func(i, j int) bool {
		return cp[i].Name < cp[j].Name
	})
}

func (cp CustomSettingList) Tidy() {
	sort.Slice(cp, func(i, j int) bool {
		return cp[i].Name < cp[j].Name
	})
}

func (ec ExternalCredentialPrincipalAccessList) Tidy() {
	sort.Slice(ec, func(i, j int) bool {
		return ec[i].ExternalCredentialPrincipal < ec[j].ExternalCredentialPrincipal
	})
}

func (ed ExternalDataSourceAccessList) Tidy() {
	sort.Slice(ed, func(i, j int) bool {
		return ed[i].ExternalDataSource < ed[j].ExternalDataSource
	})
}

func (fp *FieldPermissionsList) Tidy() {
	if len(*fp) == 0 {
		return
	}
	sort.Slice(*fp, func(i, j int) bool {
		return (*fp)[i].Field < (*fp)[j].Field
	})
	RemoveDuplicates(fp)
}

func (up UserPermissionList) Tidy() {
	sort.Slice(up, func(i, j int) bool {
		return up[i].Name < up[j].Name
	})
}

func (aa AgentAccessList) Tidy() {
	sort.Slice(aa, func(i, j int) bool {
		return aa[i].AgentName < aa[j].AgentName
	})
}

func (ea EmailRoutingAddressAccessList) Tidy() {
	sort.Slice(ea, func(i, j int) bool {
		return ea[i].Name < ea[j].Name
	})
}

func (ga GenComputingSummaryDefAccessList) Tidy() {
	sort.Slice(ga, func(i, j int) bool {
		return ga[i].ConfigName < ga[j].ConfigName
	})
}

func (sa ServicePresenceStatusAccessList) Tidy() {
	sort.Slice(sa, func(i, j int) bool {
		return sa[i].ServicePresenceStatus < sa[j].ServicePresenceStatus
	})
}

func (ds DataspaceScopeAccessList) Tidy() {
	sort.Slice(ds, func(i, j int) bool {
		return ds[i].DataspaceScope < ds[j].DataspaceScope
	})
}

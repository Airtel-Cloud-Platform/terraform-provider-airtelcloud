package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

func TestKubernetesMetadataTypeName(t *testing.T) {
	t.Parallel()

	var resp resource.MetadataResponse
	(&KubernetesResource{}).Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "airtelcloud"}, &resp)
	if resp.TypeName != "airtelcloud_kubernetes" {
		t.Fatalf("TypeName = %q", resp.TypeName)
	}
}

func TestKubernetesSchemaRequiredFields(t *testing.T) {
	t.Parallel()

	var resp resource.SchemaResponse
	(&KubernetesResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	for _, name := range []string{"name", "kubernetes_version", "networking_name", "networking_version", "availability_zone", "os_distribution", "node_pools"} {
		attr, ok := resp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("missing attribute %s", name)
		}
		if !attr.IsRequired() {
			t.Fatalf("%s must be required", name)
		}
	}

	pools, ok := resp.Schema.Attributes["node_pools"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatal("node_pools is not a list nested attribute")
	}
	if !pools.NestedObject.Attributes["flavor"].IsRequired() {
		t.Fatal("node_pools.flavor must be required")
	}
	if !pools.NestedObject.Attributes["subnet_name"].IsRequired() {
		t.Fatal("node_pools.subnet_name must be required")
	}
	if _, ok := pools.NestedObject.Attributes["name"]; ok {
		t.Fatal("node_pools.name must not be a Terraform attribute")
	}
	if _, ok := resp.Schema.Attributes["master_nodes"]; ok {
		t.Fatal("master_nodes must not be a Terraform attribute")
	}
	if _, ok := resp.Schema.Attributes["master_host_group"]; ok {
		t.Fatal("master_host_group must not be a Terraform attribute")
	}
}

func TestBuildKubernetesCreateRequest(t *testing.T) {
	ctx := context.Background()
	metaOpType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"value": types.StringType,
			"op":    types.StringType,
		},
	}
	taintType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":    types.StringType,
			"value":  types.StringType,
			"effect": types.StringType,
			"op":     types.StringType,
		},
	}
	autoscalingObj, diags := types.ObjectValueFrom(ctx, map[string]attr.Type{
		"enabled":   types.BoolType,
		"max_nodes": types.Int64Type,
	}, KubernetesAutoscalingModel{
		Enabled:  types.BoolValue(true),
		MaxNodes: types.Int64Value(2),
	})
	if diags.HasError() {
		t.Fatalf("autoscaling value: %v", diags)
	}
	labelsList, diags := types.ListValueFrom(ctx, metaOpType, []KubernetesMetaOpModel{{
		Key:   types.StringValue("test"),
		Value: types.StringValue("test"),
		Op:    types.StringValue("MetaOpSet"),
	}})
	if diags.HasError() {
		t.Fatalf("labels value: %v", diags)
	}
	annotationsList, diags := types.ListValueFrom(ctx, metaOpType, []KubernetesMetaOpModel{{
		Key:   types.StringValue("new"),
		Value: types.StringValue("new"),
		Op:    types.StringValue("MetaOpSet"),
	}})
	if diags.HasError() {
		t.Fatalf("annotations value: %v", diags)
	}
	taintsList, diags := types.ListValueFrom(ctx, taintType, []KubernetesTaintModel{{
		Key:    types.StringValue("test"),
		Value:  types.StringValue("test"),
		Effect: types.StringValue("PreferNoSchedule"),
		Op:     types.StringValue("MetaOpSet"),
	}})
	if diags.HasError() {
		t.Fatalf("taints value: %v", diags)
	}

	data := KubernetesResourceModel{
		Name:                 types.StringValue("test-kms"),
		Description:          types.StringValue("test"),
		K8sName:              types.StringValue("CKP"),
		KubernetesVersion:    types.StringValue("v1.33.7"),
		NetworkingName:       types.StringValue("calico"),
		NetworkingVersion:    types.StringValue("v3.30.6"),
		AvailabilityZone:     types.StringValue("S1"),
		OSDistribution:       types.StringValue("Ubuntu"),
		ProviderType:         types.StringValue(models.KubernetesProviderBYOH),
		ControlPlaneProvider: types.StringValue(models.KubernetesControlPlaneKamaji),
	}
	pools := []KubernetesNodePoolModel{{
		Flavor:      types.StringValue("ccd.xLarge"),
		FlavorType:  types.StringValue("Compute dense"),
		SubnetName:  types.StringValue("app-subnet"),
		Count:       types.Int64Value(0),
		Autoscaling: autoscalingObj,
		Labels:      labelsList,
		Annotations: annotationsList,
		Taints:      taintsList,
	}}

	req, diags := buildKubernetesCreateRequest(ctx, &data, pools, map[string]string{"md0": "c27614a2-0c1b-4eda-9377-dd9f8e24f3e3"})
	if diags.HasError() {
		t.Fatalf("buildKubernetesCreateRequest diagnostics: %v", diags)
	}
	if req.Cluster != "test-kms" || req.K8sInfo.WorkerNodes != 1 {
		t.Fatalf("unexpected request: %+v", req)
	}
	if req.K8sInfo.K8sVersion != "v1.33.7" || req.K8sInfo.CNIName != "calico" || req.K8sInfo.CNIVersion != "v3.30.6" {
		t.Fatalf("unexpected k8sInfo: %+v", req.K8sInfo)
	}
	pool := req.CKPProvider.BYOH.NodePools["md0"]
	if pool.AZ != "S1" || pool.HostGroup != "ccd.xLarge" || pool.GroupName != "Compute dense" || pool.Subnet != "c27614a2-0c1b-4eda-9377-dd9f8e24f3e3" || pool.Count != 0 {
		t.Fatalf("unexpected pool: %+v", pool)
	}
	if pool.Autoscaling == nil || !pool.Autoscaling.Enabled || pool.Autoscaling.MaxNodes != 2 {
		t.Fatalf("unexpected autoscaling: %+v", pool.Autoscaling)
	}
	if len(pool.Labels) != 1 || pool.Labels[0].Key != "test" || pool.Labels[0].Op != "MetaOpSet" {
		t.Fatalf("unexpected labels: %+v", pool.Labels)
	}
	if len(pool.Annotations) != 1 || pool.Annotations[0].Key != "new" {
		t.Fatalf("unexpected annotations: %+v", pool.Annotations)
	}
	if len(pool.Taints) != 1 || pool.Taints[0].Effect != "TaintEffectPreferNoSchedule" {
		t.Fatalf("unexpected taints: %+v", pool.Taints)
	}
	if req.RequiredSchedulingTags["availabilityZone"] != "S1" {
		t.Fatalf("tags = %v", req.RequiredSchedulingTags)
	}
	if req.K8sInfo.MasterNodes != 3 || req.CKPProvider.BYOH.MasterHostGroup != "" {
		t.Fatalf("unexpected control-plane defaults: %+v", req)
	}
	if data.WorkerNodes.ValueInt64() != 1 {
		t.Fatalf("worker_nodes not filled: %v", data.WorkerNodes)
	}
}

func TestKubernetesSchemaNodeCountAttributes(t *testing.T) {
	t.Parallel()

	var resp resource.SchemaResponse
	(&KubernetesResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	pools := resp.Schema.Attributes["node_pools"].(schema.ListNestedAttribute)
	desired, ok := pools.NestedObject.Attributes["desired_nodes"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("node_pools.desired_nodes must be an int64 attribute")
	}
	if !desired.Optional || !desired.Computed || desired.DeprecationMessage != "" {
		t.Fatalf("unexpected desired_nodes: %+v", desired)
	}
	count, ok := pools.NestedObject.Attributes["count"].(schema.Int64Attribute)
	if !ok {
		t.Fatal("node_pools.count must remain as a deprecated alias")
	}
	if count.DeprecationMessage == "" {
		t.Fatal("node_pools.count must be deprecated")
	}
}

func TestKubernetesNodePoolDesiredNodes(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		pool KubernetesNodePoolModel
		want int64
	}{
		"desired_nodes wins": {KubernetesNodePoolModel{DesiredNodes: types.Int64Value(3), Count: types.Int64Null()}, 3},
		"count alias":        {KubernetesNodePoolModel{DesiredNodes: types.Int64Null(), Count: types.Int64Value(2)}, 2},
		"neither set":        {KubernetesNodePoolModel{DesiredNodes: types.Int64Null(), Count: types.Int64Null()}, 0},
	}
	for name, tc := range tests {
		if got := tc.pool.desiredNodes().ValueInt64(); got != tc.want {
			t.Errorf("%s: desiredNodes() = %d, want %d", name, got, tc.want)
		}
		pool := tc.pool
		pool.normalizeNodeCount()
		if pool.DesiredNodes.ValueInt64() != tc.want || pool.Count.ValueInt64() != tc.want {
			t.Errorf("%s: normalize left desired_nodes=%v count=%v, want %d", name, pool.DesiredNodes, pool.Count, tc.want)
		}
	}
}

func TestBuildKubernetesCreateRequestDesiredNodes(t *testing.T) {
	ctx := context.Background()
	data := KubernetesResourceModel{
		Name:                 types.StringValue("test-kms"),
		K8sName:              types.StringValue("CKP"),
		KubernetesVersion:    types.StringValue("v1.33.7"),
		NetworkingName:       types.StringValue("calico"),
		NetworkingVersion:    types.StringValue("v3.30.6"),
		AvailabilityZone:     types.StringValue("S1"),
		OSDistribution:       types.StringValue("Ubuntu"),
		ProviderType:         types.StringValue(models.KubernetesProviderBYOH),
		ControlPlaneProvider: types.StringValue(models.KubernetesControlPlaneKamaji),
	}
	pools := []KubernetesNodePoolModel{
		{Flavor: types.StringValue("ccd.xLarge"), SubnetName: types.StringValue("a"), DesiredNodes: types.Int64Value(2)},
		{Flavor: types.StringValue("ccd.xLarge"), SubnetName: types.StringValue("b"), Count: types.Int64Value(3)},
	}

	req, diags := buildKubernetesCreateRequest(ctx, &data, pools, map[string]string{"md0": "id-a", "md1": "id-b"})
	if diags.HasError() {
		t.Fatalf("buildKubernetesCreateRequest diagnostics: %v", diags)
	}
	if got := req.CKPProvider.BYOH.NodePools["md0"].Count; got != 2 {
		t.Fatalf("md0 count = %d, want 2", got)
	}
	if got := req.CKPProvider.BYOH.NodePools["md1"].Count; got != 3 {
		t.Fatalf("md1 count (deprecated alias) = %d, want 3", got)
	}
	if req.K8sInfo.WorkerNodes != 5 {
		t.Fatalf("WorkerNodes = %d, want 5", req.K8sInfo.WorkerNodes)
	}
}

func TestKubernetesTaintEffectAPIValue(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"NoSchedule":       "TaintEffectNoSchedule",
		"PreferNoSchedule": "TaintEffectPreferNoSchedule",
		"NoExecute":        "TaintEffectNoExecute",
		"":                 "TaintEffectPreferNoSchedule",
	}
	for input, want := range tests {
		if got := kubernetesTaintEffectAPIValue(input); got != want {
			t.Errorf("kubernetesTaintEffectAPIValue(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestKubernetesNodePoolAPIName(t *testing.T) {
	t.Parallel()
	if got := kubernetesNodePoolAPIName(0); got != "md0" {
		t.Fatalf("kubernetesNodePoolAPIName(0) = %q", got)
	}
	if got := kubernetesNodePoolAPIName(1); got != "md1" {
		t.Fatalf("kubernetesNodePoolAPIName(1) = %q", got)
	}
}

func kubernetesTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	(&KubernetesResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func kubernetesBaseConfigMap(s schema.Schema) (map[string]tftypes.Value, tftypes.Object) {
	rootType := s.Type().TerraformType(context.Background()).(tftypes.Object)
	vals := make(map[string]tftypes.Value, len(rootType.AttributeTypes))
	for k, typ := range rootType.AttributeTypes {
		vals[k] = tftypes.NewValue(typ, nil)
	}
	vals["name"] = tftypes.NewValue(tftypes.String, "test-k8s")
	vals["kubernetes_version"] = tftypes.NewValue(tftypes.String, "v1.33.7")
	vals["networking_name"] = tftypes.NewValue(tftypes.String, "calico")
	vals["networking_version"] = tftypes.NewValue(tftypes.String, "v3.30.6")
	vals["availability_zone"] = tftypes.NewValue(tftypes.String, "S1")
	vals["os_distribution"] = tftypes.NewValue(tftypes.String, "Ubuntu")
	return vals, rootType
}

func TestKubernetesValidateConfigUnknownNodePools(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := kubernetesTestSchema(t)
	rootType := s.Type().TerraformType(ctx).(tftypes.Object)
	nodePoolsType := rootType.AttributeTypes["node_pools"].(tftypes.List)
	poolType := nodePoolsType.ElementType.(tftypes.Object)

	nullPool := func() map[string]tftypes.Value {
		m := make(map[string]tftypes.Value, len(poolType.AttributeTypes))
		for k, typ := range poolType.AttributeTypes {
			m[k] = tftypes.NewValue(typ, nil)
		}
		m["flavor"] = tftypes.NewValue(tftypes.String, "ccd.xLarge")
		m["subnet_name"] = tftypes.NewValue(tftypes.String, "app-subnet")
		return m
	}

	tests := map[string]struct {
		nodePools tftypes.Value
		wantErr   bool
	}{
		"unknown node_pools list": {
			nodePools: tftypes.NewValue(nodePoolsType, tftypes.UnknownValue),
		},
		"unknown element in known list": {
			nodePools: tftypes.NewValue(nodePoolsType, []tftypes.Value{
				tftypes.NewValue(poolType, tftypes.UnknownValue),
			}),
		},
		"unknown nested autoscaling and metadata lists": {
			nodePools: func() tftypes.Value {
				p := nullPool()
				p["desired_nodes"] = tftypes.NewValue(tftypes.Number, 0)
				p["autoscaling"] = tftypes.NewValue(poolType.AttributeTypes["autoscaling"], tftypes.UnknownValue)
				p["labels"] = tftypes.NewValue(poolType.AttributeTypes["labels"], tftypes.UnknownValue)
				p["annotations"] = tftypes.NewValue(poolType.AttributeTypes["annotations"], tftypes.UnknownValue)
				p["taints"] = tftypes.NewValue(poolType.AttributeTypes["taints"], tftypes.UnknownValue)
				return tftypes.NewValue(nodePoolsType, []tftypes.Value{tftypes.NewValue(poolType, p)})
			}(),
		},
		"unknown nested lists still validate invalid desired_nodes": {
			nodePools: func() tftypes.Value {
				p := nullPool()
				p["desired_nodes"] = tftypes.NewValue(tftypes.Number, 0)
				p["labels"] = tftypes.NewValue(poolType.AttributeTypes["labels"], tftypes.UnknownValue)
				p["annotations"] = tftypes.NewValue(poolType.AttributeTypes["annotations"], tftypes.UnknownValue)
				p["taints"] = tftypes.NewValue(poolType.AttributeTypes["taints"], tftypes.UnknownValue)
				return tftypes.NewValue(nodePoolsType, []tftypes.Value{tftypes.NewValue(poolType, p)})
			}(),
			wantErr: true,
		},
		"conflicting desired_nodes and count": {
			nodePools: func() tftypes.Value {
				p := nullPool()
				p["desired_nodes"] = tftypes.NewValue(tftypes.Number, 2)
				p["count"] = tftypes.NewValue(tftypes.Number, 3)
				return tftypes.NewValue(nodePoolsType, []tftypes.Value{tftypes.NewValue(poolType, p)})
			}(),
			wantErr: true,
		},
	}

	r := &KubernetesResource{}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			vals, rt := kubernetesBaseConfigMap(s)
			vals["node_pools"] = tc.nodePools
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Schema: s,
					Raw:    tftypes.NewValue(rt, vals),
				},
			}, &resp)
			if tc.wantErr && !resp.Diagnostics.HasError() {
				t.Fatalf("expected validation error, got none")
			}
			if !tc.wantErr && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected validation error: %v", resp.Diagnostics)
			}
		})
	}
}

func TestApplyKubernetesClusterToStateNodePools(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	s := kubernetesTestSchema(t)
	poolElemType := s.Attributes["node_pools"].GetType().(types.ListType).ElemType

	poolObjType := poolElemType.(types.ObjectType)
	autoscalingNull := types.ObjectNull(poolObjType.AttrTypes["autoscaling"].(types.ObjectType).AttrTypes)
	labelsNull := types.ListNull(poolObjType.AttrTypes["labels"].(types.ListType).ElemType)
	annotationsNull := types.ListNull(poolObjType.AttrTypes["annotations"].(types.ListType).ElemType)
	taintsNull := types.ListNull(poolObjType.AttrTypes["taints"].(types.ListType).ElemType)

	listVal, diags := types.ListValueFrom(ctx, poolElemType, []KubernetesNodePoolModel{{
		Flavor:           types.StringValue("ccd.xLarge"),
		SubnetName:       types.StringValue("app-subnet"),
		AvailabilityZone: types.StringNull(),
		DesiredNodes:     types.Int64Null(),
		Count:            types.Int64Value(2),
		Autoscaling:      autoscalingNull,
		Labels:           labelsNull,
		Annotations:      annotationsNull,
		Taints:           taintsNull,
	}})
	if diags.HasError() {
		t.Fatalf("ListValueFrom: %v", diags)
	}

	data := KubernetesResourceModel{
		Name:             types.StringValue("test-k8s"),
		AvailabilityZone: types.StringValue("S1"),
		NodePools:        listVal,
	}
	if diags := applyKubernetesClusterToState(ctx, &data, &models.KubernetesCluster{Name: "test-k8s"}); diags.HasError() {
		t.Fatalf("applyKubernetesClusterToState: %v", diags)
	}

	pools, diags := kubernetesNodePools(ctx, data.NodePools)
	if diags.HasError() || len(pools) != 1 {
		t.Fatalf("kubernetesNodePools = %v, diags=%v", pools, diags)
	}
	if pools[0].AvailabilityZone.ValueString() != "S1" {
		t.Fatalf("pool AZ = %q, want S1", pools[0].AvailabilityZone.ValueString())
	}
	if pools[0].DesiredNodes.ValueInt64() != 2 || pools[0].Count.ValueInt64() != 2 {
		t.Fatalf("normalized counts = desired:%v count:%v, want 2", pools[0].DesiredNodes, pools[0].Count)
	}
	if data.WorkerNodes.ValueInt64() != 2 {
		t.Fatalf("WorkerNodes = %d, want 2", data.WorkerNodes.ValueInt64())
	}

	imported := KubernetesResourceModel{
		Name:      types.StringValue("test-k8s"),
		NodePools: types.ListNull(poolElemType),
	}
	if diags := applyKubernetesClusterToState(ctx, &imported, &models.KubernetesCluster{Name: "test-k8s"}); diags.HasError() {
		t.Fatalf("applyKubernetesClusterToState (null node_pools): %v", diags)
	}
	if imported.WorkerNodes.ValueInt64() != 1 {
		t.Fatalf("imported WorkerNodes = %d, want 1", imported.WorkerNodes.ValueInt64())
	}
}

package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client/testutil"
	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

const objectStorageTestBasePath = "/api/storage-plugin/v1/domain/test-org/project/test-project/object-storage"

func TestCreateObjectStorageBucketRequestBody(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("POST", objectStorageTestBasePath+"/bucket", func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		body := string(bodyBytes)
		if !strings.Contains(body, `"bucket":"temporal-server-01"`) {
			t.Fatalf("missing bucket name: %s", body)
		}
		if !strings.Contains(body, `"versioning":true`) {
			t.Fatalf("missing versioning: %s", body)
		}
		if !strings.Contains(body, `"objLocking":true`) {
			t.Fatalf("missing objLocking: %s", body)
		}
		if !strings.Contains(body, `"objLockValidityDays":30`) {
			t.Fatalf("missing objLockValidityDays: %s", body)
		}
		if !strings.Contains(body, `"replicationType":"Local"`) {
			t.Fatalf("missing replicationType: %s", body)
		}
		if !strings.Contains(body, `"az":"S1"`) {
			t.Fatalf("missing az: %s", body)
		}
		if !strings.Contains(body, `"tag":"south_S1"`) {
			t.Fatalf("missing tag: %s", body)
		}
		if !strings.Contains(body, `"test":"test"`) {
			t.Fatalf("missing tags: %s", body)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	ms.AddHandler("GET", objectStorageTestBasePath+"/bucket/temporal-server-01", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"name":  "temporal-server-01",
			"state": "Active",
		})
	})

	c := newBaremetalTestClient(t, ms)
	_, err := c.CreateObjectStorageBucket(context.Background(), &models.CreateObjectStorageBucketRequest{
		Bucket: "temporal-server-01",
		Tags:   map[string]string{"test": "test"},
		Config: &models.BucketCreateConfig{
			Versioning:          true,
			ObjLocking:          true,
			ObjLockValidityDays: 30,
			Replication: &models.BucketReplicationConfig{
				ReplicationType: "Local",
				AZ:              "S1",
				Tag:             "south_S1",
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateObjectStorageBucket() error = %v", err)
	}
}

func TestDeleteObjectStorageBucketWaitsUntilGone(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	deleted := false
	ms.AddHandler("PUT", objectStorageTestBasePath+"/bucket/temporal-server-01", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	ms.AddHandler("DELETE", objectStorageTestBasePath+"/bucket/temporal-server-01", func(w http.ResponseWriter, r *http.Request) {
		deleted = true
		w.WriteHeader(http.StatusNoContent)
	})
	ms.AddHandler("GET", objectStorageTestBasePath+"/bucket/temporal-server-01", func(w http.ResponseWriter, r *http.Request) {
		if deleted {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"message":"Not found"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"name": "temporal-server-01", "state": "Active"})
	})

	c := newBaremetalTestClient(t, ms)
	if err := c.DeleteObjectStorageBucket(context.Background(), "temporal-server-01", "S1", true); err != nil {
		t.Fatalf("DeleteObjectStorageBucket() error = %v", err)
	}
}

func TestCreateBucketAccessKey(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("POST", objectStorageTestBasePath+"/bucket/pktest1312-s2/accesskey", func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		body := string(bodyBytes)
		if !strings.Contains(body, `"read_only":false`) {
			t.Fatalf("expected read_only:false in body, got: %s", body)
		}
		if !strings.Contains(body, `"expiry":1798018371`) {
			t.Fatalf("expected expiry:1798018371 in body, got: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"url":"https://south-az2-s3.cloud.airtel.in:10444","accessKey":"A9V1S6ZPG79E9HMF2MPI","secretKey":"secret-val"}`))
	})

	c := newBaremetalTestClient(t, ms)
	readOnly := false
	resp, err := c.CreateBucketAccessKey(context.Background(), "pktest1312-s2", &models.CreateAccessKeyRequest{
		ReadOnly: &readOnly,
		Expiry:   1798018371,
	})
	if err != nil {
		t.Fatalf("CreateBucketAccessKey() error = %v", err)
	}
	if resp.URL != "https://south-az2-s3.cloud.airtel.in:10444" || resp.AccessKey != "A9V1S6ZPG79E9HMF2MPI" || resp.SecretKey != "secret-val" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestCreateProjectAccessKey(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("POST", objectStorageTestBasePath+"/accesskey", func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		body := string(bodyBytes)
		if strings.Contains(body, `"read_only"`) {
			t.Fatalf("expected read_only to be omitted for project-level key, got: %s", body)
		}
		if !strings.Contains(body, `"expiry":1798018371`) {
			t.Fatalf("expected expiry:1798018371 in body, got: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"url":"https://south-s3.cloud.airtel.in","accessKey":"PROJKEY","secretKey":"proj-secret"}`))
	})

	c := newBaremetalTestClient(t, ms)
	resp, err := c.CreateAccessKey(context.Background(), &models.CreateAccessKeyRequest{
		Expiry: 1798018371,
	})
	if err != nil {
		t.Fatalf("CreateAccessKey() error = %v", err)
	}
	if resp.AccessKey != "PROJKEY" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestListAndDeleteBucketAccessKeys(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("GET", objectStorageTestBasePath+"/bucket/pktest1312-s2/accesskeys", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"count":1,"items":[{"accessKeyId":"ak-123","accessKey":"A9V1S6ZPG79E9HMF2MPI","read_only":true,"expiry":1798018371,"createTime":1795426371}]}`))
	})
	ms.AddHandler("DELETE", objectStorageTestBasePath+"/bucket/pktest1312-s2/accesskey/ak-123", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	c := newBaremetalTestClient(t, ms)
	listResp, err := c.ListBucketAccessKeys(context.Background(), "pktest1312-s2")
	if err != nil {
		t.Fatalf("ListBucketAccessKeys() error = %v", err)
	}
	if listResp.Count != 1 || len(listResp.Items) != 1 || listResp.Items[0].AccessKeyID != "ak-123" {
		t.Fatalf("unexpected list response: %+v", listResp)
	}
	if ro := listResp.Items[0].GetReadOnly(); ro == nil || !*ro {
		t.Fatalf("expected read_only=true, got %v", ro)
	}

	if err := c.DeleteBucketAccessKey(context.Background(), "pktest1312-s2", "ak-123"); err != nil {
		t.Fatalf("DeleteBucketAccessKey() error = %v", err)
	}
}

func TestListBucketAccessKeysBareArray(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("GET", objectStorageTestBasePath+"/bucket/pktest1312-s2/accesskeys", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"accessKeyId":"ak-456","accessKey":"KEY456","readOnly":false,"expiry":1798018371,"createTime":1795426371}]`))
	})

	c := newBaremetalTestClient(t, ms)
	listResp, err := c.ListBucketAccessKeys(context.Background(), "pktest1312-s2")
	if err != nil {
		t.Fatalf("ListBucketAccessKeys() error = %v", err)
	}
	if listResp.Count != 1 || len(listResp.Items) != 1 || listResp.Items[0].AccessKeyID != "ak-456" {
		t.Fatalf("unexpected list response: %+v", listResp)
	}
	if ro := listResp.Items[0].GetReadOnly(); ro == nil || *ro {
		t.Fatalf("expected readOnly=false, got %v", ro)
	}
}

func TestListAndDeleteProjectAccessKeys(t *testing.T) {
	ms := testutil.NewMockServer()
	defer ms.Close()

	ms.AddHandler("GET", objectStorageTestBasePath+"/accesskeys", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"count":1,"items":[{"accessKeyId":"ak-proj","accessKey":"PROJKEY","expiry":1798018371,"createTime":1795426371}]}`))
	})
	ms.AddHandler("DELETE", objectStorageTestBasePath+"/accesskey/ak-proj", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	c := newBaremetalTestClient(t, ms)
	listResp, err := c.ListAccessKeys(context.Background())
	if err != nil {
		t.Fatalf("ListAccessKeys() error = %v", err)
	}
	if listResp.Count != 1 || listResp.Items[0].AccessKeyID != "ak-proj" {
		t.Fatalf("unexpected list response: %+v", listResp)
	}
	if err := c.DeleteAccessKey(context.Background(), "ak-proj"); err != nil {
		t.Fatalf("DeleteAccessKey() error = %v", err)
	}
}

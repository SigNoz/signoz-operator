import json
import time
from collections.abc import Callable
from http import HTTPStatus
from typing import Any

from fixtures.environment import TEST_NAMESPACE
from fixtures.kubectl import Kubectl
from fixtures.resources import API_VERSION, RESOURCE_FINALIZER, RESOURCE_INTERVAL, await_condition, eventually
from fixtures.serviceaccounts import SERVICE_ACCOUNT_RESOURCE, SERVICE_ACCOUNTS_BASE_URL, service_account_manifest
from fixtures.signoz import SigNoz


def test_creates_the_service_account_and_records_its_id(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config))

    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Ready", "True")
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")

    resource = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)
    remote = signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{resource['status']['signozResource']['id']}")
    assert remote["name"] == service_account_name
    assert RESOURCE_FINALIZER in resource["metadata"]["finalizers"]
    assert resource["status"]["observedHash"]


def test_an_edited_spec_reaches_signoz(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]

    edited_name = f"{service_account_name}-edited"
    apply(service_account_manifest(service_account_name, provider_config, spec_name=edited_name))

    eventually(
        lambda: signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["name"] == edited_name,
        f"service account {account_id} to carry the edited name",
    )
    assert kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"] == account_id


def test_a_change_made_in_signoz_is_reverted(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]

    assert (
        signoz.put(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}", {"name": f"{service_account_name}-drifted"}).status_code
        == HTTPStatus.NO_CONTENT
    )

    eventually(
        lambda: signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["name"] == service_account_name,
        f"service account {account_id} to be restored to the spec",
    )


def test_a_suspended_resource_is_left_alone(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]

    apply(service_account_manifest(service_account_name, provider_config, suspend=True))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Suspended", "True", "Suspended")
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Ready", "False", "Suspended")

    drifted_name = f"{service_account_name}-suspended"
    assert signoz.put(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}", {"name": drifted_name}).status_code == HTTPStatus.NO_CONTENT

    # Long enough for several resyncs, so an uncorrected drift means suspend held.
    time.sleep(4 * int(RESOURCE_INTERVAL.removesuffix("s")))
    assert signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["name"] == drifted_name


def test_reclaim_delete_removes_the_service_account(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config, reclaim_policy="Delete"))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]

    kubectl.run("delete", SERVICE_ACCOUNT_RESOURCE, service_account_name, "--namespace", TEST_NAMESPACE)

    assert not kubectl.exists(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)
    # SigNoz soft-deletes service accounts by revoking keys/roles and setting status=deleted.
    eventually(
        lambda: signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["status"] == "deleted",
        f"service account {account_id} to be marked deleted in SigNoz",
    )


def test_reclaim_orphan_leaves_the_service_account(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(service_account_manifest(service_account_name, provider_config, reclaim_policy="Orphan"))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]

    kubectl.run("delete", SERVICE_ACCOUNT_RESOURCE, service_account_name, "--namespace", TEST_NAMESPACE)

    assert not kubectl.exists(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)
    assert signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["status"] == "active"


def test_an_existing_service_account_is_adopted(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    created = signoz.post(SERVICE_ACCOUNTS_BASE_URL, {"name": service_account_name})
    assert created.status_code == HTTPStatus.CREATED

    apply(service_account_manifest(service_account_name, provider_config))
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")

    assert (
        kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]
        == created.json()["data"]["id"]
    )


def test_a_json_spec_creates_the_service_account(
    kubectl: Kubectl,
    signoz: SigNoz,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(
        {
            "apiVersion": API_VERSION,
            "kind": "ServiceAccount",
            "metadata": {"name": service_account_name},
            "spec": {
                "providerConfigRef": {"name": provider_config},
                "interval": RESOURCE_INTERVAL,
                "objectTemplate": {"jsonSpec": json.dumps({"name": service_account_name})},
            },
        }
    )

    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Synced", "True")
    account_id = kubectl.get(SERVICE_ACCOUNT_RESOURCE, service_account_name, TEST_NAMESPACE)["status"]["signozResource"]["id"]
    assert signoz.data(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")["name"] == service_account_name


def test_an_unparseable_json_spec_is_terminal(
    kubectl: Kubectl,
    provider_config: str,
    service_account_name: str,
    apply: Callable[[dict[str, Any]], dict[str, Any]],
) -> None:
    apply(
        {
            "apiVersion": API_VERSION,
            "kind": "ServiceAccount",
            "metadata": {"name": service_account_name},
            "spec": {
                "providerConfigRef": {"name": provider_config},
                "interval": RESOURCE_INTERVAL,
                "objectTemplate": {"jsonSpec": "{not json"},
            },
        }
    )

    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Terminal", "True", "InvalidSpec")
    await_condition(kubectl, SERVICE_ACCOUNT_RESOURCE, service_account_name, "Ready", "False", "InvalidSpec")

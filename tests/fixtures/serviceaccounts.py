import logging
from http import HTTPStatus
from typing import Any

import pytest

from fixtures.resources import API_VERSION, RESOURCE_INTERVAL
from fixtures.signoz import SigNoz

logger = logging.getLogger(__name__)

SERVICE_ACCOUNTS_BASE_URL = "/api/v1/service_accounts"
SERVICE_ACCOUNT_RESOURCE = "serviceaccounts.resources.signoz.io"


def service_account_manifest(
    name: str,
    provider_config: str,
    spec_name: str | None = None,
    reclaim_policy: str = "Delete",
    suspend: bool = False,
) -> dict[str, Any]:
    return {
        "apiVersion": API_VERSION,
        "kind": "ServiceAccount",
        "metadata": {"name": name},
        "spec": {
            "providerConfigRef": {"name": provider_config},
            "interval": RESOURCE_INTERVAL,
            "reclaimPolicy": reclaim_policy,
            "suspend": suspend,
            "objectTemplate": {"spec": {"name": spec_name or name}},
        },
    }


@pytest.fixture
def service_account_name(signoz: SigNoz, test_id: str) -> str:
    """Deletes any SigNoz service account for this test at teardown, since an orphaned or adopted one outlives its resource."""
    name = f"e2e-{test_id}"

    yield name

    # Collect every match before deleting, so deletions don't shift later pages.
    matches = []
    offset = 0
    while True:
        listing = signoz.get(f"{SERVICE_ACCOUNTS_BASE_URL}?limit=200&offset={offset}")
        if listing.status_code != HTTPStatus.OK:
            logger.warning("Could not list service accounts to reclaim: %s", listing.text)
            return

        data = listing.json()["data"]
        accounts = data["serviceAccounts"]
        matches += [
            account["id"]
            for account in accounts
            if account["status"] != "deleted" and (account["name"] == name or account["name"].startswith(f"{name}-"))
        ]
        offset += len(accounts)
        if not accounts or offset >= data["total"]:
            break

    for account_id in matches:
        signoz.delete(f"{SERVICE_ACCOUNTS_BASE_URL}/{account_id}")

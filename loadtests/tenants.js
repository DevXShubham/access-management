import { check } from 'k6';

import http from 'k6/http';

export const options = {
    vus: 5,
    duration: '30s',
}

export default function () {
    const tenants_url = "http://access-management:8080/tenants";
    const runSuffix = `${Date.now()}-${__VU}-${__ITER}`;
    let tenantID;

    try {

    const tTenant = {
        name: `tenant-${runSuffix}`,
        description: `tenant-${runSuffix}-description`
    }

    // create tenant
    const payload = JSON.stringify({
        name: tTenant.name,
        description: tTenant.description,
    });

    const params = {
        headers: {
            'Content-Type': 'application/json',
        }
    };

    const createTenantRes = http.post(tenants_url, payload, params);
    const createdTenant = createTenantRes.json().tenant;
    tenantID = createdTenant?.id;

    const createSucceeded = check(createTenantRes, {
        'is status 201': (r) => r.status === 201,
        'tenant created': (r) => r.status === 201 && r.json().message == "tenant created",
    });

    if (!createSucceeded) {
        return;
    }

    check(createdTenant, {
        'id is present': (t) => typeof t.id === 'string' && t.id.length > 0,
        'tenant name is correct': (t) => t.name == tTenant.name,
        'tenant description is correct': (t) => t.description == tTenant.description,
    });

    // get tenant by id
    const getTenantRes = http.get(`${tenants_url}/${createdTenant.id}`)

    const getByIDSucceeded = check(getTenantRes, {
        'get by id is status 200': (r) => r.status === 200,
        'tenant found by id': (r) => r.status === 200 && r.json().message == "tenant found",
    });

    if (!getByIDSucceeded) {
        return;
    }

    let tenant = getTenantRes.json().tenant
    check(tenant, {
        'tenant name from id is correct': (t) => t.name == tTenant.name,
        'tenant description from id is correct': (t) => t.description == tTenant.description,
    })

    // get tenant by name
    const getTenantByNameRes = http.get(`${tenants_url}/name/${encodeURIComponent(createdTenant.name)}`)

    const getByNameSucceeded = check(getTenantByNameRes, {
        'get by name is status 200': (r) => r.status === 200,
        'tenant found by name': (r) => r.status === 200 && r.json().message == "tenant found",
    });

    if (!getByNameSucceeded) {
        return;
    }

    tenant = getTenantByNameRes.json().tenant
    check(tenant, {
        'tenant name from name is correct': (t) => t.name == tTenant.name,
        'tenant description from name is correct': (t) => t.description == tTenant.description,
    })

    // update tenant
    tenant.name = "updated " + tTenant.name
    tenant.description =  "updated " + tTenant.description

    const updatePayload = JSON.stringify({
        "id": tenant.id,
        "name": tenant.name,
        "description": tenant.description
    });
    const updateTenantRes = http.patch(tenants_url, updatePayload, params)

    check(updateTenantRes, {
        'update is status 202': (r) => r.status === 202,
        'tenant updated': (r) => r.status === 202 && r.json().message == "tenant updated",
    });

    if (updateTenantRes.status === 202) {
        tenant = updateTenantRes.json().tenant
        check(tenant, {
            'updated tenant name is correct': (t) => t.name == "updated " + tTenant.name,
            'updated tenant description is correct': (t) => t.description == "updated " + tTenant.description,
        });
    }

    // list tenants
    const listTenantsRes = http.get(`${tenants_url}?limit=10`)
    check(listTenantsRes, {
        'list is status 200': (r) => r.status === 200,
        'tenants retrieved': (r) => r.status === 200 && r.json().message == "tenants retrieved",
    });

    } finally {
        if (tenantID) {
            const deleteTenantRes = http.del(`${tenants_url}/${tenantID}`);
            check(deleteTenantRes, {
                'delete is status 200': (r) => r.status === 200,
                'tenant deleted': (r) => r.status === 200 && r.json().message == "tenant deleted",
            });
        }
    }
}

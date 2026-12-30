/**
 * @generated SignedSource<<24aff48410c97ccc582399ff4e5c970f>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type ApiTokenScope = "READ" | "WRITE" | "%future added value";
export type apiTokensSettingsCreateMutation$variables = {
  expiresAt?: any | null | undefined;
  householdID: string;
  name: string;
  scopes: ReadonlyArray<ApiTokenScope>;
};
export type apiTokensSettingsCreateMutation$data = {
  readonly createApiToken: {
    readonly apiToken: {
      readonly createTime: any;
      readonly expiresAt: any | null | undefined;
      readonly householdID: string;
      readonly id: string;
      readonly lastUsedAt: any | null | undefined;
      readonly name: string;
      readonly scopes: ReadonlyArray<ApiTokenScope>;
    };
    readonly token: string;
  };
};
export type apiTokensSettingsCreateMutation = {
  response: apiTokensSettingsCreateMutation$data;
  variables: apiTokensSettingsCreateMutation$variables;
};

const node: ConcreteRequest = (function(){
var v0 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "expiresAt"
},
v1 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "householdID"
},
v2 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "name"
},
v3 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "scopes"
},
v4 = [
  {
    "alias": null,
    "args": [
      {
        "kind": "Variable",
        "name": "expiresAt",
        "variableName": "expiresAt"
      },
      {
        "kind": "Variable",
        "name": "householdID",
        "variableName": "householdID"
      },
      {
        "kind": "Variable",
        "name": "name",
        "variableName": "name"
      },
      {
        "kind": "Variable",
        "name": "scopes",
        "variableName": "scopes"
      }
    ],
    "concreteType": "CreateApiTokenPayload",
    "kind": "LinkedField",
    "name": "createApiToken",
    "plural": false,
    "selections": [
      {
        "alias": null,
        "args": null,
        "kind": "ScalarField",
        "name": "token",
        "storageKey": null
      },
      {
        "alias": null,
        "args": null,
        "concreteType": "ApiToken",
        "kind": "LinkedField",
        "name": "apiToken",
        "plural": false,
        "selections": [
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "id",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "name",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "householdID",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "scopes",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "expiresAt",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "lastUsedAt",
            "storageKey": null
          },
          {
            "alias": null,
            "args": null,
            "kind": "ScalarField",
            "name": "createTime",
            "storageKey": null
          }
        ],
        "storageKey": null
      }
    ],
    "storageKey": null
  }
];
return {
  "fragment": {
    "argumentDefinitions": [
      (v0/*:: as any*/),
      (v1/*:: as any*/),
      (v2/*:: as any*/),
      (v3/*:: as any*/)
    ],
    "kind": "Fragment",
    "metadata": null,
    "name": "apiTokensSettingsCreateMutation",
    "selections": (v4/*:: as any*/),
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": [
      (v2/*:: as any*/),
      (v1/*:: as any*/),
      (v3/*:: as any*/),
      (v0/*:: as any*/)
    ],
    "kind": "Operation",
    "name": "apiTokensSettingsCreateMutation",
    "selections": (v4/*:: as any*/)
  },
  "params": {
    "cacheID": "c85d8022f737abb3654e75adcbad0a1c",
    "id": null,
    "metadata": {},
    "name": "apiTokensSettingsCreateMutation",
    "operationKind": "mutation",
    "text": "mutation apiTokensSettingsCreateMutation(\n  $name: String!\n  $householdID: ID!\n  $scopes: [ApiTokenScope!]!\n  $expiresAt: Time\n) {\n  createApiToken(name: $name, householdID: $householdID, scopes: $scopes, expiresAt: $expiresAt) {\n    token\n    apiToken {\n      id\n      name\n      householdID\n      scopes\n      expiresAt\n      lastUsedAt\n      createTime\n    }\n  }\n}\n"
  }
};
})();

(node as any).hash = "66ca983b4ad2eceb70927ba2055ad786";

export default node;

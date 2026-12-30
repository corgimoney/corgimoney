/**
 * @generated SignedSource<<3c5a6201d3d4afb97b858726f9228508>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
import { FragmentRefs } from "relay-runtime";
export type apiTokensSettingsPageQuery$variables = Record<PropertyKey, never>;
export type apiTokensSettingsPageQuery$data = {
  readonly " $fragmentSpreads": FragmentRefs<"apiTokensSettingsFragment">;
};
export type apiTokensSettingsPageQuery = {
  response: apiTokensSettingsPageQuery$data;
  variables: apiTokensSettingsPageQuery$variables;
};

const node: ConcreteRequest = {
  "fragment": {
    "argumentDefinitions": [],
    "kind": "Fragment",
    "metadata": null,
    "name": "apiTokensSettingsPageQuery",
    "selections": [
      {
        "args": null,
        "kind": "FragmentSpread",
        "name": "apiTokensSettingsFragment"
      }
    ],
    "type": "Query",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": [],
    "kind": "Operation",
    "name": "apiTokensSettingsPageQuery",
    "selections": [
      {
        "alias": null,
        "args": null,
        "concreteType": "ApiToken",
        "kind": "LinkedField",
        "name": "apiTokens",
        "plural": true,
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
    ]
  },
  "params": {
    "cacheID": "bfa717ecb020834b7a0ef83c3441c327",
    "id": null,
    "metadata": {},
    "name": "apiTokensSettingsPageQuery",
    "operationKind": "query",
    "text": "query apiTokensSettingsPageQuery {\n  ...apiTokensSettingsFragment\n}\n\nfragment apiTokensSettingsFragment on Query {\n  apiTokens {\n    id\n    name\n    scopes\n    expiresAt\n    lastUsedAt\n    createTime\n  }\n}\n"
  }
};

(node as any).hash = "dc5443e5d67a375fa0cfdd4bd61da562";

export default node;

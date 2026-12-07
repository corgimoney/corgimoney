/**
 * @generated SignedSource<<d11bd08a2d058b76e79fe0182c47ab31>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type transactionSearchSourcesMerchantsQuery$variables = {
  query: string;
};
export type transactionSearchSourcesMerchantsQuery$data = {
  readonly household: {
    readonly merchantSearch: ReadonlyArray<{
      readonly icon: string | null | undefined;
      readonly id: string;
      readonly name: string;
    }>;
  };
};
export type transactionSearchSourcesMerchantsQuery = {
  response: transactionSearchSourcesMerchantsQuery$data;
  variables: transactionSearchSourcesMerchantsQuery$variables;
};

const node: ConcreteRequest = (function(){
var v0 = [
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "query"
  }
],
v1 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "id",
  "storageKey": null
},
v2 = {
  "alias": null,
  "args": [
    {
      "kind": "Literal",
      "name": "first",
      "value": 20
    },
    {
      "kind": "Variable",
      "name": "query",
      "variableName": "query"
    }
  ],
  "concreteType": "Merchant",
  "kind": "LinkedField",
  "name": "merchantSearch",
  "plural": true,
  "selections": [
    (v1/*:: as any*/),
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
      "name": "icon",
      "storageKey": null
    }
  ],
  "storageKey": null
};
return {
  "fragment": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Fragment",
    "metadata": null,
    "name": "transactionSearchSourcesMerchantsQuery",
    "selections": [
      {
        "alias": null,
        "args": null,
        "concreteType": "Household",
        "kind": "LinkedField",
        "name": "household",
        "plural": false,
        "selections": [
          (v2/*:: as any*/)
        ],
        "storageKey": null
      }
    ],
    "type": "Query",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Operation",
    "name": "transactionSearchSourcesMerchantsQuery",
    "selections": [
      {
        "alias": null,
        "args": null,
        "concreteType": "Household",
        "kind": "LinkedField",
        "name": "household",
        "plural": false,
        "selections": [
          (v2/*:: as any*/),
          (v1/*:: as any*/)
        ],
        "storageKey": null
      }
    ]
  },
  "params": {
    "cacheID": "f2eadc14851a137986ced7955d63575c",
    "id": null,
    "metadata": {},
    "name": "transactionSearchSourcesMerchantsQuery",
    "operationKind": "query",
    "text": "query transactionSearchSourcesMerchantsQuery(\n  $query: String!\n) {\n  household {\n    merchantSearch(query: $query, first: 20) {\n      id\n      name\n      icon\n    }\n    id\n  }\n}\n"
  }
};
})();

(node as any).hash = "b0cb181c88632d69cc875ebfaed04ae6";

export default node;

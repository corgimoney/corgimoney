/**
 * @generated SignedSource<<96d151038954ed1f8d66295f0df8b871>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type mergeCategoryMutation$variables = {
  sourceID: string;
  targetID: string;
};
export type mergeCategoryMutation$data = {
  readonly mergeTransactionCategory: {
    readonly deletedTransactionCategoryID: string;
    readonly reassignedCount: number;
    readonly targetCategory: {
      readonly icon: string;
      readonly id: string;
      readonly name: string;
    };
  };
};
export type mergeCategoryMutation = {
  response: mergeCategoryMutation$data;
  variables: mergeCategoryMutation$variables;
};

const node: ConcreteRequest = (function(){
var v0 = [
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "sourceID"
  },
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "targetID"
  }
],
v1 = [
  {
    "alias": null,
    "args": [
      {
        "kind": "Variable",
        "name": "sourceID",
        "variableName": "sourceID"
      },
      {
        "kind": "Variable",
        "name": "targetID",
        "variableName": "targetID"
      }
    ],
    "concreteType": "MergeTransactionCategoryPayload",
    "kind": "LinkedField",
    "name": "mergeTransactionCategory",
    "plural": false,
    "selections": [
      {
        "alias": null,
        "args": null,
        "kind": "ScalarField",
        "name": "deletedTransactionCategoryID",
        "storageKey": null
      },
      {
        "alias": null,
        "args": null,
        "kind": "ScalarField",
        "name": "reassignedCount",
        "storageKey": null
      },
      {
        "alias": null,
        "args": null,
        "concreteType": "TransactionCategory",
        "kind": "LinkedField",
        "name": "targetCategory",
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
            "name": "icon",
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
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Fragment",
    "metadata": null,
    "name": "mergeCategoryMutation",
    "selections": (v1/*:: as any*/),
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Operation",
    "name": "mergeCategoryMutation",
    "selections": (v1/*:: as any*/)
  },
  "params": {
    "cacheID": "56dd93eb096f9750ef0b846d14db4493",
    "id": null,
    "metadata": {},
    "name": "mergeCategoryMutation",
    "operationKind": "mutation",
    "text": "mutation mergeCategoryMutation(\n  $sourceID: ID!\n  $targetID: ID!\n) {\n  mergeTransactionCategory(sourceID: $sourceID, targetID: $targetID) {\n    deletedTransactionCategoryID\n    reassignedCount\n    targetCategory {\n      id\n      name\n      icon\n    }\n  }\n}\n"
  }
};
})();

(node as any).hash = "3b7d7fcc8054ad196401de8bb66be614";

export default node;

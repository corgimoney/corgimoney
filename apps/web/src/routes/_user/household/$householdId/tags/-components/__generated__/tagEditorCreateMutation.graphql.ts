/**
 * @generated SignedSource<<87bb795add5b7ebacf2b823aced439f9>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type tagEditorCreateMutation$variables = {
  name: string;
};
export type tagEditorCreateMutation$data = {
  readonly createTag: {
    readonly id: string;
    readonly name: string;
  };
};
export type tagEditorCreateMutation = {
  response: tagEditorCreateMutation$data;
  variables: tagEditorCreateMutation$variables;
};

const node: ConcreteRequest = (function(){
var v0 = [
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "name"
  }
],
v1 = [
  {
    "alias": null,
    "args": [
      {
        "kind": "Variable",
        "name": "name",
        "variableName": "name"
      }
    ],
    "concreteType": "Tag",
    "kind": "LinkedField",
    "name": "createTag",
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
    "name": "tagEditorCreateMutation",
    "selections": (v1/*:: as any*/),
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Operation",
    "name": "tagEditorCreateMutation",
    "selections": (v1/*:: as any*/)
  },
  "params": {
    "cacheID": "dbb4fff95bd128714aa4f6c1f371d663",
    "id": null,
    "metadata": {},
    "name": "tagEditorCreateMutation",
    "operationKind": "mutation",
    "text": "mutation tagEditorCreateMutation(\n  $name: String!\n) {\n  createTag(name: $name) {\n    id\n    name\n  }\n}\n"
  }
};
})();

(node as any).hash = "2936a9d85e30bcb7c32c9d5fa638ea7d";

export default node;

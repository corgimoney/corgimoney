/**
 * @generated SignedSource<<24f9b0590edae6ccba1fc17465f55c18>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type apiTokensSettingsRevokeMutation$variables = {
  id: string;
};
export type apiTokensSettingsRevokeMutation$data = {
  readonly revokeApiToken: boolean;
};
export type apiTokensSettingsRevokeMutation = {
  response: apiTokensSettingsRevokeMutation$data;
  variables: apiTokensSettingsRevokeMutation$variables;
};

const node: ConcreteRequest = (function(){
var v0 = [
  {
    "defaultValue": null,
    "kind": "LocalArgument",
    "name": "id"
  }
],
v1 = [
  {
    "alias": null,
    "args": [
      {
        "kind": "Variable",
        "name": "id",
        "variableName": "id"
      }
    ],
    "kind": "ScalarField",
    "name": "revokeApiToken",
    "storageKey": null
  }
];
return {
  "fragment": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Fragment",
    "metadata": null,
    "name": "apiTokensSettingsRevokeMutation",
    "selections": (v1/*:: as any*/),
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Operation",
    "name": "apiTokensSettingsRevokeMutation",
    "selections": (v1/*:: as any*/)
  },
  "params": {
    "cacheID": "1b4dfe085fe2690e35eda64e1b08a1ae",
    "id": null,
    "metadata": {},
    "name": "apiTokensSettingsRevokeMutation",
    "operationKind": "mutation",
    "text": "mutation apiTokensSettingsRevokeMutation(\n  $id: ID!\n) {\n  revokeApiToken(id: $id)\n}\n"
  }
};
})();

(node as any).hash = "9c3c029ebbc2718ee53213aef881ecb3";

export default node;

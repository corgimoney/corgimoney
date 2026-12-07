/**
 * @generated SignedSource<<d8f9033df2276d9ab73139710f87447f>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
export type generalSettingsDeleteHouseholdMutation$variables = {
  id: string;
};
export type generalSettingsDeleteHouseholdMutation$data = {
  readonly deleteHousehold: {
    readonly deletedHouseholdId: string;
  };
};
export type generalSettingsDeleteHouseholdMutation = {
  response: generalSettingsDeleteHouseholdMutation$data;
  variables: generalSettingsDeleteHouseholdMutation$variables;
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
    "concreteType": "DeleteHouseholdPayload",
    "kind": "LinkedField",
    "name": "deleteHousehold",
    "plural": false,
    "selections": [
      {
        "alias": null,
        "args": null,
        "kind": "ScalarField",
        "name": "deletedHouseholdId",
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
    "name": "generalSettingsDeleteHouseholdMutation",
    "selections": (v1/*:: as any*/),
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": (v0/*:: as any*/),
    "kind": "Operation",
    "name": "generalSettingsDeleteHouseholdMutation",
    "selections": (v1/*:: as any*/)
  },
  "params": {
    "cacheID": "2b2d57a62defa9955306b3f54362f486",
    "id": null,
    "metadata": {},
    "name": "generalSettingsDeleteHouseholdMutation",
    "operationKind": "mutation",
    "text": "mutation generalSettingsDeleteHouseholdMutation(\n  $id: ID!\n) {\n  deleteHousehold(id: $id) {\n    deletedHouseholdId\n  }\n}\n"
  }
};
})();

(node as any).hash = "debc1a5e528dc992ab5adf666c96d2e8";

export default node;

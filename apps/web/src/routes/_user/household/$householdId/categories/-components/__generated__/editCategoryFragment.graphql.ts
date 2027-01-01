/**
 * @generated SignedSource<<2551af8b24686ae416d272094a1dfcd2>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ReaderFragment } from 'relay-runtime';
import { FragmentRefs } from "relay-runtime";
export type editCategoryFragment$data = {
  readonly icon: string;
  readonly id: string;
  readonly isImmutable: boolean;
  readonly name: string;
  readonly transactionCount: number;
  readonly " $fragmentType": "editCategoryFragment";
};
export type editCategoryFragment$key = {
  readonly " $data"?: editCategoryFragment$data;
  readonly " $fragmentSpreads": FragmentRefs<"editCategoryFragment">;
};

const node: ReaderFragment = {
  "argumentDefinitions": [],
  "kind": "Fragment",
  "metadata": null,
  "name": "editCategoryFragment",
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
    },
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "isImmutable",
      "storageKey": null
    },
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "transactionCount",
      "storageKey": null
    }
  ],
  "type": "TransactionCategory",
  "abstractKey": null
};

(node as any).hash = "76eda06ecb064b5043493ad08b2601c4";

export default node;

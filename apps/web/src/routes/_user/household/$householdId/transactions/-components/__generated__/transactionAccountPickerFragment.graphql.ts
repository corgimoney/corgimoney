/**
 * @generated SignedSource<<dc8797be18aaa94e476c11e8543c3973>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ReaderInlineDataFragment } from 'relay-runtime';
import { FragmentRefs } from "relay-runtime";
export type transactionAccountPickerFragment$data = {
  readonly balance: string;
  readonly householdCurrency: {
    readonly code: string;
  };
  readonly icon: string | null | undefined;
  readonly latestTransaction: {
    readonly datetime: any;
  } | null | undefined;
  readonly name: string;
  readonly user: {
    readonly isSynthetic: boolean;
    readonly name: string;
  };
  readonly " $fragmentType": "transactionAccountPickerFragment";
};
export type transactionAccountPickerFragment$key = {
  readonly " $data"?: transactionAccountPickerFragment$data;
  readonly " $fragmentSpreads": FragmentRefs<"transactionAccountPickerFragment">;
};

const node: ReaderInlineDataFragment = {
  "kind": "InlineDataFragment",
  "name": "transactionAccountPickerFragment"
};

(node as any).hash = "cc4bbbb9f5a47842de93e1cdd9b6f61c";

export default node;

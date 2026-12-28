/**
 * @generated SignedSource<<5c774c2d29cd89309d6bda3cd4c59e49>>
 * @lightSyntaxTransform
 */

/* tslint:disable */
/* eslint-disable */
// @ts-nocheck

import { ConcreteRequest } from 'relay-runtime';
import { FragmentRefs } from "relay-runtime";
export type UpdateTransactionInput = {
  categoryID?: string | null | undefined;
  clearDescription?: boolean | null | undefined;
  clearMerchant?: boolean | null | undefined;
  datetime?: any | null | undefined;
  description?: string | null | undefined;
  excludeFromReports?: boolean | null | undefined;
  merchantID?: string | null | undefined;
  pending?: boolean | null | undefined;
};
export type UpdateTransactionEntryInput = {
  accountID?: string | null | undefined;
  amount?: string | null | undefined;
};
export type UpdateInvestmentLotInput = {
  amount?: string | null | undefined;
  investmentID?: string | null | undefined;
  price?: string | null | undefined;
};
export type mobileEditTransactionMutation$variables = {
  editEntry0: boolean;
  editEntry1: boolean;
  editLot0: boolean;
  editLot1: boolean;
  entry0: string;
  entry0Input: UpdateTransactionEntryInput;
  entry1: string;
  entry1Input: UpdateTransactionEntryInput;
  id: string;
  input: UpdateTransactionInput;
  lot0: string;
  lot0Input: UpdateInvestmentLotInput;
  lot1: string;
  lot1Input: UpdateInvestmentLotInput;
  merchantName?: string | null | undefined;
  tagNames?: ReadonlyArray<string> | null | undefined;
};
export type mobileEditTransactionMutation$data = {
  readonly entry0?: {
    readonly node: {
      readonly account: {
        readonly balance: string;
        readonly id: string;
        readonly user: {
          readonly isSynthetic: boolean;
          readonly name: string;
        };
        readonly value: string;
      };
      readonly accountID: string;
      readonly amount: string;
      readonly id: string;
    } | null | undefined;
  };
  readonly entry1?: {
    readonly node: {
      readonly account: {
        readonly balance: string;
        readonly id: string;
        readonly user: {
          readonly isSynthetic: boolean;
          readonly name: string;
        };
        readonly value: string;
      };
      readonly accountID: string;
      readonly amount: string;
      readonly id: string;
    } | null | undefined;
  };
  readonly lot0?: {
    readonly node: {
      readonly amount: string;
      readonly id: string;
      readonly investment: {
        readonly account: {
          readonly id: string;
          readonly value: string;
        };
        readonly amount: string;
        readonly id: string;
        readonly value: string;
      };
      readonly investmentID: string;
      readonly price: string;
    } | null | undefined;
  };
  readonly lot1?: {
    readonly node: {
      readonly amount: string;
      readonly id: string;
      readonly investment: {
        readonly account: {
          readonly id: string;
          readonly value: string;
        };
        readonly amount: string;
        readonly id: string;
        readonly value: string;
      };
      readonly investmentID: string;
      readonly price: string;
    } | null | undefined;
  };
  readonly updateTransaction: {
    readonly node: {
      readonly id: string;
      readonly " $fragmentSpreads": FragmentRefs<"editTransactionDialogTransactionFragment" | "mobileEditTransactionFragment" | "transactionCardFragment">;
    } | null | undefined;
  };
};
export type mobileEditTransactionMutation = {
  response: mobileEditTransactionMutation$data;
  variables: mobileEditTransactionMutation$variables;
};

const node: ConcreteRequest = (function(){
var v0 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "editEntry0"
},
v1 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "editEntry1"
},
v2 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "editLot0"
},
v3 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "editLot1"
},
v4 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "entry0"
},
v5 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "entry0Input"
},
v6 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "entry1"
},
v7 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "entry1Input"
},
v8 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "id"
},
v9 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "input"
},
v10 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "lot0"
},
v11 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "lot0Input"
},
v12 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "lot1"
},
v13 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "lot1Input"
},
v14 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "merchantName"
},
v15 = {
  "defaultValue": null,
  "kind": "LocalArgument",
  "name": "tagNames"
},
v16 = [
  {
    "kind": "Variable",
    "name": "id",
    "variableName": "entry0"
  },
  {
    "kind": "Variable",
    "name": "input",
    "variableName": "entry0Input"
  }
],
v17 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "id",
  "storageKey": null
},
v18 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "amount",
  "storageKey": null
},
v19 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "accountID",
  "storageKey": null
},
v20 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "balance",
  "storageKey": null
},
v21 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "name",
  "storageKey": null
},
v22 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "isSynthetic",
  "storageKey": null
},
v23 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "value",
  "storageKey": null
},
v24 = [
  {
    "alias": null,
    "args": null,
    "concreteType": "TransactionEntry",
    "kind": "LinkedField",
    "name": "node",
    "plural": false,
    "selections": [
      (v17/*:: as any*/),
      (v18/*:: as any*/),
      (v19/*:: as any*/),
      {
        "alias": null,
        "args": null,
        "concreteType": "Account",
        "kind": "LinkedField",
        "name": "account",
        "plural": false,
        "selections": [
          (v17/*:: as any*/),
          (v20/*:: as any*/),
          {
            "alias": null,
            "args": null,
            "concreteType": "User",
            "kind": "LinkedField",
            "name": "user",
            "plural": false,
            "selections": [
              (v21/*:: as any*/),
              (v22/*:: as any*/)
            ],
            "storageKey": null
          },
          (v23/*:: as any*/)
        ],
        "storageKey": null
      }
    ],
    "storageKey": null
  }
],
v25 = [
  {
    "kind": "Variable",
    "name": "id",
    "variableName": "entry1"
  },
  {
    "kind": "Variable",
    "name": "input",
    "variableName": "entry1Input"
  }
],
v26 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "price",
  "storageKey": null
},
v27 = [
  {
    "alias": null,
    "args": null,
    "concreteType": "InvestmentLot",
    "kind": "LinkedField",
    "name": "node",
    "plural": false,
    "selections": [
      (v17/*:: as any*/),
      (v18/*:: as any*/),
      (v26/*:: as any*/),
      {
        "alias": null,
        "args": null,
        "kind": "ScalarField",
        "name": "investmentID",
        "storageKey": null
      },
      {
        "alias": null,
        "args": null,
        "concreteType": "Investment",
        "kind": "LinkedField",
        "name": "investment",
        "plural": false,
        "selections": [
          (v17/*:: as any*/),
          (v18/*:: as any*/),
          (v23/*:: as any*/),
          {
            "alias": null,
            "args": null,
            "concreteType": "Account",
            "kind": "LinkedField",
            "name": "account",
            "plural": false,
            "selections": [
              (v17/*:: as any*/),
              (v23/*:: as any*/)
            ],
            "storageKey": null
          }
        ],
        "storageKey": null
      }
    ],
    "storageKey": null
  }
],
v28 = {
  "condition": "editLot0",
  "kind": "Condition",
  "passingValue": true,
  "selections": [
    {
      "alias": "lot0",
      "args": [
        {
          "kind": "Variable",
          "name": "id",
          "variableName": "lot0"
        },
        {
          "kind": "Variable",
          "name": "input",
          "variableName": "lot0Input"
        }
      ],
      "concreteType": "InvestmentLotEdge",
      "kind": "LinkedField",
      "name": "updateInvestmentLot",
      "plural": false,
      "selections": (v27/*:: as any*/),
      "storageKey": null
    }
  ]
},
v29 = {
  "condition": "editLot1",
  "kind": "Condition",
  "passingValue": true,
  "selections": [
    {
      "alias": "lot1",
      "args": [
        {
          "kind": "Variable",
          "name": "id",
          "variableName": "lot1"
        },
        {
          "kind": "Variable",
          "name": "input",
          "variableName": "lot1Input"
        }
      ],
      "concreteType": "InvestmentLotEdge",
      "kind": "LinkedField",
      "name": "updateInvestmentLot",
      "plural": false,
      "selections": (v27/*:: as any*/),
      "storageKey": null
    }
  ]
},
v30 = [
  {
    "kind": "Variable",
    "name": "id",
    "variableName": "id"
  },
  {
    "kind": "Variable",
    "name": "input",
    "variableName": "input"
  },
  {
    "kind": "Variable",
    "name": "merchantName",
    "variableName": "merchantName"
  },
  {
    "kind": "Variable",
    "name": "tagNames",
    "variableName": "tagNames"
  }
],
v31 = {
  "alias": null,
  "args": null,
  "concreteType": "User",
  "kind": "LinkedField",
  "name": "user",
  "plural": false,
  "selections": [
    (v21/*:: as any*/),
    (v22/*:: as any*/),
    (v17/*:: as any*/)
  ],
  "storageKey": null
},
v32 = [
  {
    "alias": null,
    "args": null,
    "concreteType": "TransactionEntry",
    "kind": "LinkedField",
    "name": "node",
    "plural": false,
    "selections": [
      (v17/*:: as any*/),
      (v18/*:: as any*/),
      (v19/*:: as any*/),
      {
        "alias": null,
        "args": null,
        "concreteType": "Account",
        "kind": "LinkedField",
        "name": "account",
        "plural": false,
        "selections": [
          (v17/*:: as any*/),
          (v20/*:: as any*/),
          (v31/*:: as any*/),
          (v23/*:: as any*/)
        ],
        "storageKey": null
      }
    ],
    "storageKey": null
  }
],
v33 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "icon",
  "storageKey": null
},
v34 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "datetime",
  "storageKey": null
},
v35 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "excludeFromReports",
  "storageKey": null
},
v36 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "pending",
  "storageKey": null
},
v37 = {
  "alias": null,
  "args": null,
  "kind": "ScalarField",
  "name": "type",
  "storageKey": null
},
v38 = {
  "alias": null,
  "args": null,
  "concreteType": "HouseholdCurrency",
  "kind": "LinkedField",
  "name": "householdCurrency",
  "plural": false,
  "selections": [
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "code",
      "storageKey": null
    },
    (v17/*:: as any*/)
  ],
  "storageKey": null
},
v39 = {
  "alias": null,
  "args": null,
  "concreteType": "Account",
  "kind": "LinkedField",
  "name": "account",
  "plural": false,
  "selections": [
    (v17/*:: as any*/),
    (v21/*:: as any*/),
    (v33/*:: as any*/),
    (v37/*:: as any*/),
    {
      "alias": null,
      "args": null,
      "kind": "ScalarField",
      "name": "archived",
      "storageKey": null
    },
    (v20/*:: as any*/),
    (v31/*:: as any*/),
    (v38/*:: as any*/)
  ],
  "storageKey": null
};
return {
  "fragment": {
    "argumentDefinitions": [
      (v0/*:: as any*/),
      (v1/*:: as any*/),
      (v2/*:: as any*/),
      (v3/*:: as any*/),
      (v4/*:: as any*/),
      (v5/*:: as any*/),
      (v6/*:: as any*/),
      (v7/*:: as any*/),
      (v8/*:: as any*/),
      (v9/*:: as any*/),
      (v10/*:: as any*/),
      (v11/*:: as any*/),
      (v12/*:: as any*/),
      (v13/*:: as any*/),
      (v14/*:: as any*/),
      (v15/*:: as any*/)
    ],
    "kind": "Fragment",
    "metadata": null,
    "name": "mobileEditTransactionMutation",
    "selections": [
      {
        "condition": "editEntry0",
        "kind": "Condition",
        "passingValue": true,
        "selections": [
          {
            "alias": "entry0",
            "args": (v16/*:: as any*/),
            "concreteType": "TransactionEntryEdge",
            "kind": "LinkedField",
            "name": "updateTransactionEntry",
            "plural": false,
            "selections": (v24/*:: as any*/),
            "storageKey": null
          }
        ]
      },
      {
        "condition": "editEntry1",
        "kind": "Condition",
        "passingValue": true,
        "selections": [
          {
            "alias": "entry1",
            "args": (v25/*:: as any*/),
            "concreteType": "TransactionEntryEdge",
            "kind": "LinkedField",
            "name": "updateTransactionEntry",
            "plural": false,
            "selections": (v24/*:: as any*/),
            "storageKey": null
          }
        ]
      },
      (v28/*:: as any*/),
      (v29/*:: as any*/),
      {
        "alias": null,
        "args": (v30/*:: as any*/),
        "concreteType": "TransactionEdge",
        "kind": "LinkedField",
        "name": "updateTransaction",
        "plural": false,
        "selections": [
          {
            "alias": null,
            "args": null,
            "concreteType": "Transaction",
            "kind": "LinkedField",
            "name": "node",
            "plural": false,
            "selections": [
              (v17/*:: as any*/),
              {
                "args": null,
                "kind": "FragmentSpread",
                "name": "mobileEditTransactionFragment"
              },
              {
                "args": null,
                "kind": "FragmentSpread",
                "name": "transactionCardFragment"
              },
              {
                "args": null,
                "kind": "FragmentSpread",
                "name": "editTransactionDialogTransactionFragment"
              }
            ],
            "storageKey": null
          }
        ],
        "storageKey": null
      }
    ],
    "type": "Mutation",
    "abstractKey": null
  },
  "kind": "Request",
  "operation": {
    "argumentDefinitions": [
      (v8/*:: as any*/),
      (v9/*:: as any*/),
      (v14/*:: as any*/),
      (v15/*:: as any*/),
      (v4/*:: as any*/),
      (v5/*:: as any*/),
      (v0/*:: as any*/),
      (v6/*:: as any*/),
      (v7/*:: as any*/),
      (v1/*:: as any*/),
      (v10/*:: as any*/),
      (v11/*:: as any*/),
      (v2/*:: as any*/),
      (v12/*:: as any*/),
      (v13/*:: as any*/),
      (v3/*:: as any*/)
    ],
    "kind": "Operation",
    "name": "mobileEditTransactionMutation",
    "selections": [
      {
        "condition": "editEntry0",
        "kind": "Condition",
        "passingValue": true,
        "selections": [
          {
            "alias": "entry0",
            "args": (v16/*:: as any*/),
            "concreteType": "TransactionEntryEdge",
            "kind": "LinkedField",
            "name": "updateTransactionEntry",
            "plural": false,
            "selections": (v32/*:: as any*/),
            "storageKey": null
          }
        ]
      },
      {
        "condition": "editEntry1",
        "kind": "Condition",
        "passingValue": true,
        "selections": [
          {
            "alias": "entry1",
            "args": (v25/*:: as any*/),
            "concreteType": "TransactionEntryEdge",
            "kind": "LinkedField",
            "name": "updateTransactionEntry",
            "plural": false,
            "selections": (v32/*:: as any*/),
            "storageKey": null
          }
        ]
      },
      (v28/*:: as any*/),
      (v29/*:: as any*/),
      {
        "alias": null,
        "args": (v30/*:: as any*/),
        "concreteType": "TransactionEdge",
        "kind": "LinkedField",
        "name": "updateTransaction",
        "plural": false,
        "selections": [
          {
            "alias": null,
            "args": null,
            "concreteType": "Transaction",
            "kind": "LinkedField",
            "name": "node",
            "plural": false,
            "selections": [
              (v17/*:: as any*/),
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "description",
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "concreteType": "Merchant",
                "kind": "LinkedField",
                "name": "merchant",
                "plural": false,
                "selections": [
                  (v17/*:: as any*/),
                  (v21/*:: as any*/),
                  (v33/*:: as any*/)
                ],
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "concreteType": "TagConnection",
                "kind": "LinkedField",
                "name": "tags",
                "plural": false,
                "selections": [
                  {
                    "alias": null,
                    "args": null,
                    "concreteType": "TagEdge",
                    "kind": "LinkedField",
                    "name": "edges",
                    "plural": true,
                    "selections": [
                      {
                        "alias": null,
                        "args": null,
                        "concreteType": "Tag",
                        "kind": "LinkedField",
                        "name": "node",
                        "plural": false,
                        "selections": [
                          (v17/*:: as any*/),
                          (v21/*:: as any*/)
                        ],
                        "storageKey": null
                      }
                    ],
                    "storageKey": null
                  }
                ],
                "storageKey": null
              },
              (v34/*:: as any*/),
              (v35/*:: as any*/),
              (v36/*:: as any*/),
              (v31/*:: as any*/),
              {
                "alias": null,
                "args": null,
                "concreteType": "TransactionCategory",
                "kind": "LinkedField",
                "name": "category",
                "plural": false,
                "selections": [
                  (v17/*:: as any*/),
                  (v21/*:: as any*/),
                  (v37/*:: as any*/),
                  (v33/*:: as any*/)
                ],
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "concreteType": "TransactionEntry",
                "kind": "LinkedField",
                "name": "transactionEntries",
                "plural": true,
                "selections": [
                  (v17/*:: as any*/),
                  (v18/*:: as any*/),
                  (v39/*:: as any*/),
                  {
                    "alias": null,
                    "args": null,
                    "concreteType": "Transaction",
                    "kind": "LinkedField",
                    "name": "transaction",
                    "plural": false,
                    "selections": [
                      (v17/*:: as any*/),
                      (v36/*:: as any*/),
                      (v35/*:: as any*/),
                      {
                        "alias": null,
                        "args": null,
                        "concreteType": "TransactionCategory",
                        "kind": "LinkedField",
                        "name": "category",
                        "plural": false,
                        "selections": [
                          (v21/*:: as any*/),
                          (v37/*:: as any*/),
                          (v33/*:: as any*/),
                          (v17/*:: as any*/)
                        ],
                        "storageKey": null
                      },
                      (v34/*:: as any*/)
                    ],
                    "storageKey": null
                  }
                ],
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "concreteType": "InvestmentLot",
                "kind": "LinkedField",
                "name": "investmentLots",
                "plural": true,
                "selections": [
                  (v17/*:: as any*/),
                  (v18/*:: as any*/),
                  (v26/*:: as any*/),
                  {
                    "alias": null,
                    "args": null,
                    "concreteType": "Investment",
                    "kind": "LinkedField",
                    "name": "investment",
                    "plural": false,
                    "selections": [
                      (v17/*:: as any*/),
                      (v21/*:: as any*/),
                      {
                        "alias": null,
                        "args": null,
                        "kind": "ScalarField",
                        "name": "symbol",
                        "storageKey": null
                      },
                      (v37/*:: as any*/),
                      (v39/*:: as any*/),
                      (v38/*:: as any*/)
                    ],
                    "storageKey": null
                  },
                  {
                    "alias": null,
                    "args": null,
                    "concreteType": "Transaction",
                    "kind": "LinkedField",
                    "name": "transaction",
                    "plural": false,
                    "selections": [
                      (v17/*:: as any*/),
                      (v36/*:: as any*/),
                      {
                        "alias": null,
                        "args": null,
                        "concreteType": "TransactionCategory",
                        "kind": "LinkedField",
                        "name": "category",
                        "plural": false,
                        "selections": [
                          (v21/*:: as any*/),
                          (v17/*:: as any*/)
                        ],
                        "storageKey": null
                      },
                      (v34/*:: as any*/)
                    ],
                    "storageKey": null
                  }
                ],
                "storageKey": null
              },
              {
                "alias": null,
                "args": null,
                "kind": "ScalarField",
                "name": "categoryID",
                "storageKey": null
              }
            ],
            "storageKey": null
          }
        ],
        "storageKey": null
      }
    ]
  },
  "params": {
    "cacheID": "6844aec86190baad3d050d58e80fcebb",
    "id": null,
    "metadata": {},
    "name": "mobileEditTransactionMutation",
    "operationKind": "mutation",
    "text": "mutation mobileEditTransactionMutation(\n  $id: ID!\n  $input: UpdateTransactionInput!\n  $merchantName: String\n  $tagNames: [String!]\n  $entry0: ID!\n  $entry0Input: UpdateTransactionEntryInput!\n  $editEntry0: Boolean!\n  $entry1: ID!\n  $entry1Input: UpdateTransactionEntryInput!\n  $editEntry1: Boolean!\n  $lot0: ID!\n  $lot0Input: UpdateInvestmentLotInput!\n  $editLot0: Boolean!\n  $lot1: ID!\n  $lot1Input: UpdateInvestmentLotInput!\n  $editLot1: Boolean!\n) {\n  entry0: updateTransactionEntry(id: $entry0, input: $entry0Input) @include(if: $editEntry0) {\n    node {\n      id\n      amount\n      accountID\n      account {\n        id\n        balance\n        user {\n          name\n          isSynthetic\n          id\n        }\n        value\n      }\n    }\n  }\n  entry1: updateTransactionEntry(id: $entry1, input: $entry1Input) @include(if: $editEntry1) {\n    node {\n      id\n      amount\n      accountID\n      account {\n        id\n        balance\n        user {\n          name\n          isSynthetic\n          id\n        }\n        value\n      }\n    }\n  }\n  lot0: updateInvestmentLot(id: $lot0, input: $lot0Input) @include(if: $editLot0) {\n    node {\n      id\n      amount\n      price\n      investmentID\n      investment {\n        id\n        amount\n        value\n        account {\n          id\n          value\n        }\n      }\n    }\n  }\n  lot1: updateInvestmentLot(id: $lot1, input: $lot1Input) @include(if: $editLot1) {\n    node {\n      id\n      amount\n      price\n      investmentID\n      investment {\n        id\n        amount\n        value\n        account {\n          id\n          value\n        }\n      }\n    }\n  }\n  updateTransaction(id: $id, input: $input, merchantName: $merchantName, tagNames: $tagNames) {\n    node {\n      id\n      ...mobileEditTransactionFragment\n      ...transactionCardFragment\n      ...editTransactionDialogTransactionFragment\n    }\n  }\n}\n\nfragment editTransactionDialogTransactionFragment on Transaction {\n  ...mobileEditTransactionFragment\n  merchant {\n    id\n    name\n    icon\n  }\n  tags {\n    edges {\n      node {\n        id\n        name\n      }\n    }\n  }\n  id\n  description\n  datetime\n  categoryID\n  excludeFromReports\n  pending\n  category {\n    id\n    name\n    type\n  }\n  investmentLots {\n    ...investmentLotCardFragment\n    id\n    amount\n    price\n    investment {\n      id\n      account {\n        id\n      }\n    }\n  }\n  transactionEntries {\n    ...transactionEntryCardFragment\n    id\n    amount\n    account {\n      id\n    }\n  }\n}\n\nfragment investmentLotCardFragment on InvestmentLot {\n  id\n  amount\n  price\n  investment {\n    name\n    symbol\n    householdCurrency {\n      code\n      id\n    }\n    id\n  }\n  transaction {\n    id\n    pending\n    category {\n      name\n      id\n    }\n    datetime\n  }\n}\n\nfragment mobileEditTransactionFragment on Transaction {\n  id\n  description\n  merchant {\n    id\n    name\n    icon\n  }\n  tags {\n    edges {\n      node {\n        id\n        name\n      }\n    }\n  }\n  datetime\n  excludeFromReports\n  pending\n  user {\n    name\n    isSynthetic\n    id\n  }\n  category {\n    id\n    name\n    type\n    icon\n  }\n  transactionEntries {\n    id\n    amount\n    account {\n      id\n      name\n      icon\n      type\n      archived\n      balance\n      user {\n        name\n        isSynthetic\n        id\n      }\n      householdCurrency {\n        code\n        id\n      }\n    }\n  }\n  investmentLots {\n    id\n    amount\n    price\n    investment {\n      id\n      name\n      symbol\n      type\n      account {\n        id\n        name\n        icon\n        type\n        archived\n        balance\n        user {\n          name\n          isSynthetic\n          id\n        }\n        householdCurrency {\n          code\n          id\n        }\n      }\n    }\n  }\n}\n\nfragment transactionCardFragment on Transaction {\n  id\n  excludeFromReports\n  pending\n  merchant {\n    id\n    name\n    icon\n  }\n  ...transactionTagsFragment\n  transactionEntries {\n    id\n    amount\n    account {\n      name\n      householdCurrency {\n        code\n        id\n      }\n      id\n    }\n  }\n  investmentLots {\n    id\n    amount\n    price\n    investment {\n      name\n      symbol\n      type\n      account {\n        name\n        id\n      }\n      householdCurrency {\n        code\n        id\n      }\n      id\n    }\n  }\n  category {\n    name\n    type\n    icon\n    id\n  }\n}\n\nfragment transactionEntryCardFragment on TransactionEntry {\n  id\n  amount\n  account {\n    name\n    householdCurrency {\n      code\n      id\n    }\n    id\n  }\n  transaction {\n    id\n    pending\n    excludeFromReports\n    category {\n      name\n      type\n      icon\n      id\n    }\n    datetime\n  }\n}\n\nfragment transactionTagsFragment on Transaction {\n  tags {\n    edges {\n      node {\n        name\n        id\n      }\n    }\n  }\n}\n"
  }
};
})();

(node as any).hash = "e2da91ce2fcdab8442123a49e611313b";

export default node;
